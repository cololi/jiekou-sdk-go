# jiekou-go SDK restructure & quality/perf upgrades

**Date:** 2026-05-10
**Status:** Approved (pending plan)
**Owner:** kunliang.cao@gmail.com
**Target version:** v0.2.0 (breaking)

## Goal

Migrate the `jiekou-go` Go SDK to a `pkg/` + `internal/` + `cmd/` layout, split
oversized files along clear seams, harden the HTTP transport for production
load, and add lint/CI infrastructure that matches what `CONTRIBUTING.md`
already documents.

## Non-goals

- Adding new endpoints, models, or features.
- Rewriting the public API of any subpackage. Function signatures stay the
  same; only their import paths move.
- Removing the `integration` build-tag opt-in tests. They stay as-is.
- Adding non-stdlib dependencies. The SDK remains stdlib-only.

## Background

The current layout (5,106 lines, 7 subpackages) is functional and idiomatic
for Go libraries, but the user has explicitly opted into the
`golang-standards/project-layout` style (`pkg/`, `internal/`, `cmd/`). The
rationale is consistency with their other SDKs; we accept the breaking-change
cost in exchange.

Several files have grown past comfortable read-in-one-sitting size
(`client.go` 368, `audio/popular.go` 385, `video/service.go` 246,
`llm/types.go` 229), and the integration test helper lives at
`/testutil` where any consumer of the module can import it — both worth
fixing while we are touching the tree anyway.

The default `http.Client` is fine for low-rate use but caps idle connections
per host at 2, which is a footgun for any service issuing more than a couple
of concurrent requests. The default config will switch to a tuned transport
the SDK owns.

## Target directory layout

```
jiekou-sdk-go/
├── api/                                # slug → path/async metadata, error code refs
├── cmd/                                # reserved (no CLI today)
├── docs/
├── examples/                           # imports updated to pkg/...
├── internal/
│   ├── sse/                            # unchanged
│   ├── testutil/                       # moved from /testutil
│   └── transport/                      # split from client.go (doRaw, retries, error parse)
├── pkg/
│   ├── jiekou/                         # was the root package
│   │   ├── client.go
│   │   ├── options.go
│   │   ├── errors.go
│   │   ├── types.go
│   │   └── doc.go
│   ├── llm/
│   ├── image/
│   ├── video/
│   ├── audio/
│   ├── tasks/
│   └── billing/
├── .github/workflows/ci.yml
├── .golangci.yml
├── Makefile
├── go.mod
├── README.md
├── CHANGELOG.md
├── CONTRIBUTING.md
└── LICENSE
```

### `api/`

Holds the slug catalog. Currently the slug constants are scattered inside
`pkg/llm`, `pkg/image`, `pkg/video`, `pkg/audio`. Moving them into a single
`api/` package would create circular imports (subpackages need to know slugs;
the slug catalog needs to live somewhere shared). For v0.2.0 we keep slugs
co-located with their service packages; `api/` is reserved for a future
catalog effort and ships empty (with a `doc.go` describing the intent), so
the standard layout shape is recognisable. **Open to dropping `api/` if you'd
rather not have an empty directory** — flagged in the plan.

### `cmd/`

Reserved. No executable today. Empty directory with a `doc.go` describing
its purpose, same rationale as `api/`.

### `internal/transport`

Owns:

- `Transport` struct: holds `*http.Client`, base URL, API key, retry config,
  logger, default headers, user-agent.
- `Do`, `DoStream`, `Get`, `Post`, `PostStream` — same signatures as the
  current `*Client` methods.
- `doRaw`, `buildRequest`, `parseAPIError`, `backoff`, `firstNonEmpty`,
  `isContextErr`, `ensureLeadingSlash`.

The public `pkg/jiekou.Client` type wraps `*transport.Transport` and exposes
the same methods as before so subpackage `Doer` interfaces continue to be
satisfied without modification.

## File-splitting plan

| Current file (lines)            | Splits into                                                       |
| ------------------------------- | ----------------------------------------------------------------- |
| `client.go` (368)               | `pkg/jiekou/client.go` (~80) + `internal/transport/transport.go` + `internal/transport/retry.go` + `internal/transport/errparse.go` |
| `audio/popular.go` (385)        | `audio/minimax.go`, `audio/elevenlabs.go`, `audio/glm.go`, `audio/fish.go`, `audio/gemini.go` (one file per vendor) |
| `video/service.go` (246)        | `video/service.go` (Service + Submit/Sync) + `video/slugs.go` (constants + `IsAsync`/`Path`) |
| `image/popular.go` (185)        | Keep as-is unless natural vendor seams emerge during the split.   |
| `llm/types.go` (229)            | `llm/types_message.go`, `llm/types_request.go`, `llm/types_response.go` |

Splits are mechanical (move declarations, keep package + imports). No logic
changes. Each split is verified by `go build ./... && go vet ./... && go test ./...`.

## Performance changes

### sync.Pool for request body marshaling

Today every JSON request allocates a fresh `[]byte` via `json.Marshal`. New
path:

```go
var bufPool = sync.Pool{New: func() any { return new(bytes.Buffer) }}

buf := bufPool.Get().(*bytes.Buffer)
buf.Reset()
defer bufPool.Put(buf)
enc := json.NewEncoder(buf)
enc.SetEscapeHTML(false)
if err := enc.Encode(body); err != nil { ... }
```

Note: `json.Encoder.Encode` appends a trailing newline. We trim it (or
ignore it; servers tolerate trailing whitespace). The streaming reader is
unaffected. Returning the buffer to the pool happens *after* the request
completes (`bytes.Reader` over `buf.Bytes()` doesn't retain the buffer; we
reset on next Get).

### Tuned default `http.Transport`

When the caller does **not** pass `WithHTTPClient`, the SDK constructs:

```go
&http.Transport{
    Proxy:                 http.ProxyFromEnvironment,
    DialContext:           (&net.Dialer{Timeout: 30*time.Second, KeepAlive: 30*time.Second}).DialContext,
    ForceAttemptHTTP2:     true,
    MaxIdleConns:          256,
    MaxIdleConnsPerHost:   100,
    MaxConnsPerHost:       0,
    IdleConnTimeout:       90 * time.Second,
    TLSHandshakeTimeout:   10 * time.Second,
    ExpectContinueTimeout: 1 * time.Second,
    ResponseHeaderTimeout: 0, // streaming endpoints set their own
}
```

Wrapped in `&http.Client{}` (no `Timeout` — we use context deadlines).

If the caller supplies `WithHTTPClient`, we use theirs untouched.

### Other

- `bytes.Reader` already used for retry-safe replays — no change.
- `bufio.Reader` already used in `internal/sse` — no change.
- Avoid string concatenation in hot paths where `strings.Builder` is
  clearly better. Audit during the splits but no speculative rewrites.

## Code quality

### `.golangci.yml`

Enable: `errcheck`, `govet` (with `shadow`), `staticcheck`, `gosec`,
`gocritic`, `revive`, `unconvert`, `unparam`, `misspell`, `gofumpt`,
`ineffassign`, `nakedret`.

Disable noisy linters: `gochecknoglobals`, `gochecknoinits` (we use globals
deliberately for slug constants and pools).

Exclude `examples/` from `gosec` (these are demos that may hardcode
configuration for clarity).

Pin a `golangci-lint` version that supports Go 1.26 in CI; document in
`Makefile` that local users may need a newer release.

### Makefile

```
.PHONY: build test test-race lint vet fmt cover tidy

build:    go build ./...
test:     go test ./... -count=1
test-race:go test ./... -race -count=1
vet:      go vet ./...
lint:     golangci-lint run ./...
fmt:      gofumpt -l -w .
cover:    go test ./... -coverprofile=coverage.out -covermode=atomic
tidy:     go mod tidy
```

### `.github/workflows/ci.yml`

- Trigger: `push` and `pull_request`.
- Steps: checkout, `setup-go@v5` with `go-version: '1.26'`, cache modules,
  `make vet`, `make lint`, `make test-race`.
- One job; no matrix initially (single Go version we support).

### New unit tests

Add `*_test.go` files for `audio`, `billing`, `image`, `tasks`, `video`
using `httptest.NewServer` plus `WithBaseURL`/`WithHTTPClient`. Each test:

- Builds a fake server that records the inbound request (path, method,
  headers, body shape).
- Returns a canned JSON response.
- Asserts the typed response decodes and the request fields land where
  expected.

Coverage target: > 60% for each subpackage. Existing `_integration_test.go`
files (build-tag gated) stay untouched.

## Migration / breaking change

`go.mod` module path stays `github.com/cololi/jiekou-go`. Imports change:

```go
// Before (v0.1.x):
import jiekou "github.com/cololi/jiekou-go"
import "github.com/cololi/jiekou-go/llm"

// After (v0.2.0):
import jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
import "github.com/cololi/jiekou-go/pkg/llm"
```

Tag the release as **v0.2.0**. Add a top-level entry in `CHANGELOG.md`:

```
## [0.2.0] - 2026-05-10

### Changed
- BREAKING: packages moved under pkg/. Update imports from
  github.com/cololi/jiekou-go → github.com/cololi/jiekou-go/pkg/jiekou
  (and similarly for llm/, image/, video/, audio/, tasks/, billing/).
- Default HTTP transport now tunes idle connection pooling and HTTP/2 for
  production load. Pass WithHTTPClient to retain old behavior.

### Added
- Makefile, .golangci.yml, .github/workflows/ci.yml.
- Unit-test coverage for audio, billing, image, tasks, video.
- internal/transport package; internal/testutil moved from root.

### Performance
- sync.Pool-backed JSON encoding reduces per-request allocations.
```

Update `README.md`'s import lines, package map, and the Quick start to
match. Update every `examples/*/main.go`.

## Testing strategy for the migration

After each phase (each phase is one or two commits), the following must
pass:

- `go build ./...`
- `go vet ./...`
- `go test ./... -count=1` (unit only; integration is build-tag gated)

After the full migration:

- `go test ./... -race -count=1`
- `golangci-lint run ./...`

If any step fails, the phase is reverted and re-attempted; we don't carry a
broken tree forward.

## Risks

- **Import path rewrite breaks consumers.** Mitigated by clear `CHANGELOG.md`
  entry, version bump, and README migration note. We do not attempt a
  re-export shim at the old root — it would add maintenance burden and
  the user explicitly opted into the breaking change.
- **`golangci-lint` Go 1.26 support lag.** Mitigated by pinning a known-
  working version in CI and documenting locally. CI lint may be temporarily
  reduced if no compatible release exists at migration time.
- **Test isolation when adding unit tests.** `httptest.NewServer` plus
  injected base URL is the same pattern already used by `client_test.go`;
  low risk.

## Out of scope (deferred)

- Slug catalog consolidation into `api/`. Too disruptive for this pass.
- Adding more example programs.
- Adding benchmarks (we will rely on observation of the perf changes
  rather than gating on benchmark deltas).
- Restructuring the public API (e.g., builder pattern, generics-based
  request builders). Surface stays unchanged.
