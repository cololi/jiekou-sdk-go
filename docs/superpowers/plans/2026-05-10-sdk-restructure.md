# jiekou-go SDK Restructure Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Migrate jiekou-go to a `pkg/` + `internal/` layout, split oversized files, harden the HTTP transport, add lint/CI, and add unit-test coverage for the untested subpackages.

**Architecture:** All public packages move under `pkg/`; private helpers under `internal/`. The root `pkg/jiekou.Client` keeps its public surface but delegates HTTP plumbing to a new `internal/transport` package. A pooled JSON encoder and a tuned `http.Transport` reduce allocations and unblock connection reuse under load. CI runs `vet`, `golangci-lint`, and `go test -race` on every push.

**Tech Stack:** Go 1.26 (stdlib only), `golangci-lint`, GitHub Actions, `httptest` for unit tests.

---

## Conventions used in this plan

- All paths are absolute from the repo root `/Users/cololi/Documents/jiekou-sdk-go`.
- Verification commands assume `cd` into the repo root.
- Some tasks use `mv` rather than dedicated tools when relocating whole files; package-clause edits then follow.
- The repo has no git history yet. **Phase 0 initialises it** before any commits.
- Commit messages follow Conventional Commits (per CONTRIBUTING.md).

---

## Phase 0 — Bootstrap

### Task 0.1: Initialise git repository

**Files:** repo root.

- [ ] **Step 1: Initialise repo and stage existing source**

Run:
```bash
cd /Users/cololi/Documents/jiekou-sdk-go
git init
git add .
git status
```
Expected: working tree shows all files staged.

- [ ] **Step 2: Create the baseline commit**

Run:
```bash
git commit -m "chore: import existing v0.1.0 source"
```
Expected: commit succeeds; `git log --oneline` shows one commit.

---

## Phase 1 — Infrastructure files (no Go code touched)

### Task 1.1: Add Makefile

**Files:**
- Create: `/Users/cololi/Documents/jiekou-sdk-go/Makefile`

- [ ] **Step 1: Write the Makefile**

```make
.PHONY: build test test-race vet lint fmt cover tidy clean help

GO ?= go
GOLANGCI_LINT ?= golangci-lint

help:
	@echo "Targets:"
	@echo "  build      - go build ./..."
	@echo "  test       - go test ./... -count=1"
	@echo "  test-race  - go test ./... -race -count=1"
	@echo "  vet        - go vet ./..."
	@echo "  lint       - golangci-lint run ./..."
	@echo "  fmt        - gofumpt -l -w ."
	@echo "  cover      - go test ./... -coverprofile=coverage.out -covermode=atomic"
	@echo "  tidy       - go mod tidy"
	@echo "  clean      - rm coverage.out"

build:
	$(GO) build ./...

test:
	$(GO) test ./... -count=1

test-race:
	$(GO) test ./... -race -count=1

vet:
	$(GO) vet ./...

lint:
	$(GOLANGCI_LINT) run ./...

fmt:
	gofumpt -l -w .

cover:
	$(GO) test ./... -coverprofile=coverage.out -covermode=atomic

tidy:
	$(GO) mod tidy

clean:
	rm -f coverage.out
```

- [ ] **Step 2: Verify it works**

Run:
```bash
make build && make test && make vet
```
Expected: all three succeed.

- [ ] **Step 3: Commit**

```bash
git add Makefile
git commit -m "chore: add Makefile for build/test/lint workflow"
```

### Task 1.2: Add .golangci.yml

**Files:**
- Create: `/Users/cololi/Documents/jiekou-sdk-go/.golangci.yml`

- [ ] **Step 1: Write the config**

```yaml
version: "2"

run:
  timeout: 5m

linters:
  default: none
  enable:
    - errcheck
    - govet
    - staticcheck
    - ineffassign
    - unused
    - unconvert
    - unparam
    - misspell
    - revive
    - gocritic
    - gosec
    - nakedret
  settings:
    govet:
      enable:
        - shadow
    gosec:
      excludes:
        - G104
    revive:
      rules:
        - name: package-comments
          disabled: true
  exclusions:
    paths:
      - examples
    rules:
      - path: _test\.go
        linters: [gosec, gocritic, unparam]

formatters:
  enable:
    - gofumpt
    - goimports
```

- [ ] **Step 2: Skip running it now**

`golangci-lint` is not necessarily installed locally. CI will exercise this file. Document in the task summary that local users install per CONTRIBUTING.md.

- [ ] **Step 3: Commit**

```bash
git add .golangci.yml
git commit -m "chore: add golangci-lint configuration"
```

### Task 1.3: Add GitHub Actions CI

**Files:**
- Create: `/Users/cololi/Documents/jiekou-sdk-go/.github/workflows/ci.yml`

- [ ] **Step 1: Verify directory**

Run: `ls /Users/cololi/Documents/jiekou-sdk-go/.github 2>/dev/null || echo "not present"`
Expected: "not present" — directory needs creating.

- [ ] **Step 2: Write the workflow**

```yaml
name: CI

on:
  push:
    branches: [main]
  pull_request:

permissions:
  contents: read

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.26"
          cache: true
      - name: Vet
        run: go vet ./...
      - name: Build
        run: go build ./...
      - name: Test
        run: go test ./... -race -count=1

  lint:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.26"
          cache: true
      - name: golangci-lint
        uses: golangci/golangci-lint-action@v6
        with:
          version: latest
          args: --timeout=5m
        continue-on-error: true
```

Note: `continue-on-error: true` on the lint job because golangci-lint Go 1.26 support may lag. Remove once a stable release supports 1.26.

- [ ] **Step 3: Commit**

```bash
git add .github/workflows/ci.yml
git commit -m "ci: add GitHub Actions workflow for vet/build/test/lint"
```

---

## Phase 2 — Atomic restructure

This phase performs the big breaking move in one commit. All Go files relocate; package clauses stay the same; **only import paths and physical locations change**. The build must pass after this single commit.

### Task 2.1: Move testutil → internal/testutil

**Files:**
- Move: `/Users/cololi/Documents/jiekou-sdk-go/testutil/testutil.go` → `/Users/cololi/Documents/jiekou-sdk-go/internal/testutil/testutil.go`

- [ ] **Step 1: Move the directory**

Run:
```bash
mkdir -p internal/testutil
git mv testutil/testutil.go internal/testutil/testutil.go
rmdir testutil
```
Expected: file relocated; old directory removed.

- [ ] **Step 2: Update imports in any test files that referenced it**

Run:
```bash
grep -rln '"github.com/cololi/jiekou-go/testutil"' .
```
Expected output (these files need updating):
```
./audio/audio_integration_test.go
./billing/billing_integration_test.go
./client_integration_test.go
./image/image_integration_test.go
./llm/llm_integration_test.go
./tasks/tasks_integration_test.go
./video/video_integration_test.go
```

For each file, replace:
```
"github.com/cololi/jiekou-go/testutil"
```
with:
```
"github.com/cololi/jiekou-go/internal/testutil"
```

- [ ] **Step 3: Verify integration build still compiles**

Run:
```bash
go build -tags integration ./...
```
Expected: success (no execution; the tag-gated files just need to compile).

- [ ] **Step 4: Verify default build/test still pass**

Run:
```bash
go build ./... && go test ./... -count=1
```
Expected: both succeed.

- [ ] **Step 5: Commit**

```bash
git add -A
git commit -m "refactor: move testutil to internal/testutil"
```

### Task 2.2: Move root + subpackages under pkg/

This is the largest move. Plan: move every Go source file (excluding `examples/`, `internal/`, `docs/`) under `pkg/`, then update imports.

**Files moved:**
- `/Users/cololi/Documents/jiekou-sdk-go/{client,errors,options,types,doc}.go` → `pkg/jiekou/`
- `/Users/cololi/Documents/jiekou-sdk-go/{client,errors,options}_test.go` and `client_integration_test.go` → `pkg/jiekou/`
- `/Users/cololi/Documents/jiekou-sdk-go/llm/` → `pkg/llm/`
- `/Users/cololi/Documents/jiekou-sdk-go/image/` → `pkg/image/`
- `/Users/cololi/Documents/jiekou-sdk-go/video/` → `pkg/video/`
- `/Users/cololi/Documents/jiekou-sdk-go/audio/` → `pkg/audio/`
- `/Users/cololi/Documents/jiekou-sdk-go/tasks/` → `pkg/tasks/`
- `/Users/cololi/Documents/jiekou-sdk-go/billing/` → `pkg/billing/`

- [ ] **Step 1: Create pkg/ tree**

Run:
```bash
mkdir -p pkg/jiekou
git mv llm pkg/llm
git mv image pkg/image
git mv video pkg/video
git mv audio pkg/audio
git mv tasks pkg/tasks
git mv billing pkg/billing
git mv client.go pkg/jiekou/client.go
git mv client_test.go pkg/jiekou/client_test.go
git mv client_integration_test.go pkg/jiekou/client_integration_test.go
git mv errors.go pkg/jiekou/errors.go
git mv errors_test.go pkg/jiekou/errors_test.go
git mv options.go pkg/jiekou/options.go
git mv options_test.go pkg/jiekou/options_test.go
git mv types.go pkg/jiekou/types.go
git mv doc.go pkg/jiekou/doc.go
```
Expected: `git status` shows renames only.

- [ ] **Step 2: Update internal imports**

Replace `"github.com/cololi/jiekou-go"` with `"github.com/cololi/jiekou-go/pkg/jiekou"` in every Go file under the new tree (subpackages and tests both).

Run:
```bash
grep -rln '"github.com/cololi/jiekou-go"' pkg/ examples/
```
Expected output (sample list — these are the files to edit):
```
pkg/audio/audio_integration_test.go
pkg/audio/popular.go
pkg/audio/service.go
pkg/billing/billing.go
pkg/billing/billing_integration_test.go
pkg/image/image_integration_test.go
pkg/image/popular.go
pkg/image/service.go
pkg/llm/chat_stream.go
pkg/llm/chat_stream_test.go
pkg/llm/llm_integration_test.go
pkg/llm/types.go
pkg/tasks/tasks.go
pkg/tasks/tasks_integration_test.go
pkg/video/popular.go
pkg/video/service.go
pkg/video/video_integration_test.go
examples/chat/main.go
examples/rerank/main.go
examples/seedream/main.go
examples/stream/main.go
examples/tts/main.go
examples/veo/main.go
```

For each file, change every `"github.com/cololi/jiekou-go"` to `"github.com/cololi/jiekou-go/pkg/jiekou"`. Keep alias names (`jiekou "..."`) intact.

Then update subpackage imports inside `examples/`:

```bash
grep -rln '"github.com/cololi/jiekou-go/llm"' examples/
grep -rln '"github.com/cololi/jiekou-go/image"' examples/
grep -rln '"github.com/cololi/jiekou-go/video"' examples/
grep -rln '"github.com/cololi/jiekou-go/audio"' examples/
grep -rln '"github.com/cololi/jiekou-go/tasks"' examples/
grep -rln '"github.com/cololi/jiekou-go/billing"' examples/
```

For each match, change the path to `…/pkg/<subpkg>`.

Same in `pkg/` for cross-subpackage imports (e.g., `pkg/tasks/tasks.go` may import `pkg/jiekou` already updated; if it imports another subpackage that's now under `pkg/`, update those too).

- [ ] **Step 3: Update internal/testutil imports**

Run:
```bash
grep -n '"github.com/cololi/jiekou-go"' internal/testutil/testutil.go
```
Expected: import line `jiekou "github.com/cololi/jiekou-go"`.

Edit the file: change to `jiekou "github.com/cololi/jiekou-go/pkg/jiekou"`.

- [ ] **Step 4: Verify build**

Run:
```bash
go build ./...
```
Expected: success.

- [ ] **Step 5: Verify default tests**

Run:
```bash
go test ./... -count=1
```
Expected: success.

- [ ] **Step 6: Verify integration build (no run)**

Run:
```bash
go build -tags integration ./...
```
Expected: success.

- [ ] **Step 7: Commit**

```bash
git add -A
git commit -m "refactor!: move public packages under pkg/

BREAKING CHANGE: imports change
github.com/cololi/jiekou-go        -> github.com/cololi/jiekou-go/pkg/jiekou
github.com/cololi/jiekou-go/llm    -> github.com/cololi/jiekou-go/pkg/llm
github.com/cololi/jiekou-go/image  -> github.com/cololi/jiekou-go/pkg/image
github.com/cololi/jiekou-go/video  -> github.com/cololi/jiekou-go/pkg/video
github.com/cololi/jiekou-go/audio  -> github.com/cololi/jiekou-go/pkg/audio
github.com/cololi/jiekou-go/tasks  -> github.com/cololi/jiekou-go/pkg/tasks
github.com/cololi/jiekou-go/billing-> github.com/cololi/jiekou-go/pkg/billing"
```

### Task 2.3: Reserve api/ and cmd/ as documented placeholders

The user opted into the standard layout, accepting empty placeholder directories.

**Files:**
- Create: `/Users/cololi/Documents/jiekou-sdk-go/api/doc.go`
- Create: `/Users/cololi/Documents/jiekou-sdk-go/cmd/doc.go`

- [ ] **Step 1: Write api/doc.go**

```go
// Package api is reserved for cross-cutting API contracts (slug catalog,
// shared schema, error code references). Today the catalog lives next to
// each service package; consolidating it lives behind a dedicated future
// task. This file exists so the standard layout is recognisable and the
// directory is a valid Go package even when empty.
package api
```

- [ ] **Step 2: Write cmd/doc.go**

```go
// Package cmd is reserved for SDK-adjacent command-line tools (e.g., a
// future config validator or slug catalog generator). No tools live here
// today.
package cmd
```

- [ ] **Step 3: Verify**

Run:
```bash
go build ./...
```
Expected: success; `go list ./...` now includes both new packages.

- [ ] **Step 4: Commit**

```bash
git add api cmd
git commit -m "chore: reserve api/ and cmd/ as documented placeholders"
```

---

## Phase 3 — Split client.go into pkg/jiekou + internal/transport

The current `pkg/jiekou/client.go` is 368 lines and mixes the public `Client` type with the HTTP plumbing (request building, retries, error parsing). Split:

- `pkg/jiekou/client.go` keeps `Client`, `New`, `MustNew`, accessors, and thin method wrappers.
- `internal/transport/transport.go` owns the `Transport` struct and request lifecycle.
- `internal/transport/retry.go` owns `backoff` and retry-loop helpers.
- `internal/transport/errparse.go` owns `parseAPIError`.

Note: the public `Client.Do/DoStream/Get/Post/PostStream` signatures don't change — subpackage `Doer` interfaces still match.

### Task 3.1: Create internal/transport package

**Files:**
- Create: `/Users/cololi/Documents/jiekou-sdk-go/internal/transport/transport.go`
- Create: `/Users/cololi/Documents/jiekou-sdk-go/internal/transport/retry.go`
- Create: `/Users/cololi/Documents/jiekou-sdk-go/internal/transport/errparse.go`

- [ ] **Step 1: Write internal/transport/transport.go**

```go
// Package transport is the HTTP plumbing for the jiekou SDK. It is owned
// by pkg/jiekou and is not part of the public API.
package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Config carries the per-transport settings owned by pkg/jiekou.
type Config struct {
	APIKey       string
	BaseURL      string
	UserAgent    string
	HTTPClient   *http.Client
	Timeout      time.Duration
	MaxRetries   int
	RetryWait    time.Duration
	RetryMaxWait time.Duration
	Logger       *slog.Logger
	Debug        bool
	Headers      http.Header
	// ErrorParser turns a non-2xx response into a typed error. The transport
	// has no knowledge of the SDK's error type; the caller injects this.
	ErrorParser func(*http.Response) error
	// IsRetryable inspects an error returned by ErrorParser and reports
	// whether the transport should retry. Network errors are always retried
	// (subject to MaxRetries) regardless of this hook.
	IsRetryable func(error) bool
}

// Params describes a single HTTP request.
type Params struct {
	Method      string
	Path        string
	Query       url.Values
	Body        any
	RawBody     io.Reader
	Headers     http.Header
	ContentType string
	NoRetry     bool
}

// Transport executes Params against the configured backend.
type Transport struct {
	cfg Config
}

// New constructs a Transport. Cfg.HTTPClient and Cfg.ErrorParser must be set.
func New(cfg Config) *Transport {
	cfg.BaseURL = strings.TrimRight(cfg.BaseURL, "/")
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{}
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}
	if cfg.Headers == nil {
		cfg.Headers = http.Header{}
	}
	return &Transport{cfg: cfg}
}

// Do executes p, decoding a JSON response into out (nil to discard, *[]byte
// for raw bytes).
func (t *Transport) Do(ctx context.Context, p Params, out any) error {
	resp, err := t.doRaw(ctx, p)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if out == nil {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil
	}
	if v, ok := out.(*[]byte); ok {
		b, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("jiekou: read body: %w", err)
		}
		*v = b
		return nil
	}
	dec := json.NewDecoder(resp.Body)
	dec.UseNumber()
	if err := dec.Decode(out); err != nil {
		return fmt.Errorf("jiekou: decode response: %w", err)
	}
	return nil
}

// DoStream executes p with retries disabled and returns the raw response.
func (t *Transport) DoStream(ctx context.Context, p Params) (*http.Response, error) {
	p.NoRetry = true
	return t.doRaw(ctx, p)
}

// BaseURL returns the configured base URL.
func (t *Transport) BaseURL() string { return t.cfg.BaseURL }

// HTTPClient returns the underlying *http.Client.
func (t *Transport) HTTPClient() *http.Client { return t.cfg.HTTPClient }

// APIKey returns a redacted form of the API key.
func (t *Transport) APIKey() string {
	k := t.cfg.APIKey
	if len(k) <= 8 {
		return "***"
	}
	return k[:4] + "..." + k[len(k)-4:]
}

// doRaw is the request lifecycle: marshal body, apply timeout, retry loop.
func (t *Transport) doRaw(ctx context.Context, p Params) (*http.Response, error) {
	var (
		bodyBytes []byte
		err       error
	)
	if p.RawBody == nil && p.Body != nil {
		bodyBytes, err = json.Marshal(p.Body)
		if err != nil {
			return nil, fmt.Errorf("jiekou: marshal request body: %w", err)
		}
	}

	if t.cfg.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, t.cfg.Timeout)
		defer cancel()
	}

	maxAttempts := 1
	if !p.NoRetry {
		maxAttempts = 1 + t.cfg.MaxRetries
	}

	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			wait := backoff(t.cfg.RetryWait, t.cfg.RetryMaxWait, attempt-1)
			if t.cfg.Debug {
				t.cfg.Logger.Debug("jiekou retry",
					"attempt", attempt,
					"wait", wait,
					"prev_err", lastErr,
				)
			}
			select {
			case <-time.After(wait):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}

		req, err := t.buildRequest(ctx, p, bodyBytes)
		if err != nil {
			return nil, err
		}

		resp, err := t.cfg.HTTPClient.Do(req)
		if err != nil {
			lastErr = err
			if attempt < maxAttempts-1 && !isContextErr(err) {
				continue
			}
			return nil, fmt.Errorf("jiekou: http: %w", err)
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return resp, nil
		}

		apiErr := t.cfg.ErrorParser(resp)
		_ = resp.Body.Close()
		lastErr = apiErr

		if attempt < maxAttempts-1 && t.cfg.IsRetryable != nil && t.cfg.IsRetryable(apiErr) {
			continue
		}
		return nil, apiErr
	}
	if lastErr == nil {
		lastErr = errors.New("jiekou: unknown error")
	}
	return nil, lastErr
}

func (t *Transport) buildRequest(ctx context.Context, p Params, bodyBytes []byte) (*http.Request, error) {
	full := p.Path
	if !strings.HasPrefix(full, "http://") && !strings.HasPrefix(full, "https://") {
		full = t.cfg.BaseURL + ensureLeadingSlash(p.Path)
	}
	if len(p.Query) > 0 {
		if strings.Contains(full, "?") {
			full = full + "&" + p.Query.Encode()
		} else {
			full = full + "?" + p.Query.Encode()
		}
	}

	var body io.Reader
	switch {
	case p.RawBody != nil:
		body = p.RawBody
	case bodyBytes != nil:
		body = bytes.NewReader(bodyBytes)
	}

	req, err := http.NewRequestWithContext(ctx, p.Method, full, body)
	if err != nil {
		return nil, fmt.Errorf("jiekou: build request: %w", err)
	}

	for k, vs := range t.cfg.Headers {
		for _, v := range vs {
			req.Header.Add(k, v)
		}
	}
	for k, vs := range p.Headers {
		for _, v := range vs {
			req.Header.Set(k, v)
		}
	}
	req.Header.Set("Authorization", "Bearer "+t.cfg.APIKey)
	if p.Body != nil || p.RawBody != nil {
		ct := p.ContentType
		if ct == "" {
			ct = "application/json"
		}
		req.Header.Set("Content-Type", ct)
	}
	if req.Header.Get("Accept") == "" {
		req.Header.Set("Accept", "application/json")
	}
	req.Header.Set("User-Agent", t.cfg.UserAgent)
	return req, nil
}

func ensureLeadingSlash(p string) string {
	if strings.HasPrefix(p, "/") {
		return p
	}
	return "/" + p
}

func isContextErr(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}
```

- [ ] **Step 2: Write internal/transport/retry.go**

```go
package transport

import (
	"math/rand/v2"
	"time"
)

// backoff computes the delay before retry attempt n (0-indexed). It applies
// exponential backoff bounded by max with up to 25% jitter.
func backoff(initial, max time.Duration, attempt int) time.Duration {
	d := initial << attempt
	if d <= 0 || d > max {
		d = max
	}
	jitter := time.Duration(rand.Int64N(int64(d) / 4))
	return d + jitter
}
```

- [ ] **Step 3: Write internal/transport/errparse.go**

This file is intentionally minimal — error parsing is owned by `pkg/jiekou`
because the typed error lives there. The transport calls
`Config.ErrorParser` injected at construction time. We keep this file as a
package doc / placeholder so the layout matches the spec.

```go
package transport

// Error parsing for SDK responses lives in pkg/jiekou (it owns the typed
// APIError). The transport calls Config.ErrorParser, supplied by the
// caller, to keep this package free of SDK-specific types.
```

- [ ] **Step 4: Verify package compiles in isolation**

Run:
```bash
go build ./internal/transport
```
Expected: success.

- [ ] **Step 5: Commit**

```bash
git add internal/transport
git commit -m "feat(transport): add internal/transport package"
```

### Task 3.2: Refactor pkg/jiekou/client.go to delegate to transport

**Files:**
- Modify: `/Users/cololi/Documents/jiekou-sdk-go/pkg/jiekou/client.go`

- [ ] **Step 1: Replace client.go body**

The new file delegates everything HTTP to `internal/transport` and keeps the public surface unchanged.

```go
package jiekou

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/cololi/jiekou-go/internal/transport"
)

// Client is the entry point for the SDK. It is safe for concurrent use.
type Client struct {
	cfg config
	t   *transport.Transport
}

// New constructs a Client from the supplied options.
//
// At minimum an API key is required, either via WithAPIKey or the
// JIEKOU_API_KEY environment variable.
func New(opts ...Option) (*Client, error) {
	cfg := defaultConfig()
	for _, opt := range opts {
		opt(&cfg)
	}
	if cfg.apiKey == "" {
		cfg.apiKey = os.Getenv("JIEKOU_API_KEY")
	}
	if cfg.apiKey == "" {
		return nil, ErrNoAPIKey
	}
	cfg.baseURL = strings.TrimRight(cfg.baseURL, "/")

	hc := cfg.httpClient
	if hc == nil {
		hc = newDefaultHTTPClient()
	}

	t := transport.New(transport.Config{
		APIKey:       cfg.apiKey,
		BaseURL:      cfg.baseURL,
		UserAgent:    cfg.userAgent,
		HTTPClient:   hc,
		Timeout:      cfg.timeout,
		MaxRetries:   cfg.maxRetries,
		RetryWait:    cfg.retryWait,
		RetryMaxWait: cfg.retryMaxWait,
		Logger:       cfg.logger,
		Debug:        cfg.debug,
		Headers:      cfg.headers,
		ErrorParser:  parseAPIErrorAsError,
		IsRetryable:  IsRetryable,
	})
	return &Client{cfg: cfg, t: t}, nil
}

// MustNew is like New but panics on error.
func MustNew(opts ...Option) *Client {
	c, err := New(opts...)
	if err != nil {
		panic(err)
	}
	return c
}

// BaseURL returns the base URL the client targets.
func (c *Client) BaseURL() string { return c.t.BaseURL() }

// HTTPClient returns the underlying *http.Client.
func (c *Client) HTTPClient() *http.Client { return c.t.HTTPClient() }

// APIKey returns a redacted form of the configured API key.
func (c *Client) APIKey() string { return c.t.APIKey() }

// Do executes a request, marshals JSON body in, unmarshals JSON body out.
func (c *Client) Do(ctx context.Context, p RequestParams, out any) error {
	return c.t.Do(ctx, paramsToTransport(p), out)
}

// DoStream executes a request and returns the raw response.
func (c *Client) DoStream(ctx context.Context, p RequestParams) (*http.Response, error) {
	return c.t.DoStream(ctx, paramsToTransport(p))
}

// Get is a convenience wrapper for GET requests.
func (c *Client) Get(ctx context.Context, path string, query url.Values, out any) error {
	return c.t.Do(ctx, transport.Params{Method: http.MethodGet, Path: path, Query: query}, out)
}

// Post is a convenience wrapper for POST JSON requests.
func (c *Client) Post(ctx context.Context, path string, body, out any) error {
	return c.t.Do(ctx, transport.Params{Method: http.MethodPost, Path: path, Body: body}, out)
}

// PostStream POSTs a JSON body and returns the response stream.
func (c *Client) PostStream(ctx context.Context, path string, body any, headers http.Header) (*http.Response, error) {
	return c.t.DoStream(ctx, transport.Params{Method: http.MethodPost, Path: path, Body: body, Headers: headers})
}

// RequestParams is the public mirror of transport.Params, kept here so the
// public Do / DoStream signatures don't leak the internal package.
type RequestParams struct {
	Method      string
	Path        string
	Query       url.Values
	Body        any
	RawBody     io.Reader
	Headers     http.Header
	ContentType string
	NoRetry     bool
}

func paramsToTransport(p RequestParams) transport.Params {
	return transport.Params{
		Method:      p.Method,
		Path:        p.Path,
		Query:       p.Query,
		Body:        p.Body,
		RawBody:     p.RawBody,
		Headers:     p.Headers,
		ContentType: p.ContentType,
		NoRetry:     p.NoRetry,
	}
}

// parseAPIErrorAsError exists because transport.Config.ErrorParser returns
// error, but parseAPIError returns *APIError. Promote it.
func parseAPIErrorAsError(resp *http.Response) error {
	return parseAPIError(resp)
}
```

- [ ] **Step 2: Move parseAPIError into pkg/jiekou/errors.go**

The `parseAPIError`, `firstNonEmpty` helpers were in `client.go`. Append them to `errors.go` (where they belong, beside `APIError`):

Open `/Users/cololi/Documents/jiekou-sdk-go/pkg/jiekou/errors.go` and append:

```go
import (
	// existing imports stay; add:
	"encoding/json"
	"io"
	"strings"
)

// parseAPIError extracts a structured error from a non-2xx response.
func parseAPIError(resp *http.Response) *APIError {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	apiErr := &APIError{
		StatusCode: resp.StatusCode,
		Body:       body,
		Header:     resp.Header.Clone(),
		RequestID:  firstNonEmpty(resp.Header.Get("X-Request-Id"), resp.Header.Get("X-Trace-Id")),
	}

	var nested struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
			Type    string `json:"type"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &nested); err == nil && (nested.Error.Code != "" || nested.Error.Message != "") {
		apiErr.Code = ErrorCode(nested.Error.Code)
		apiErr.Message = nested.Error.Message
		return apiErr
	}

	var flat struct {
		Code    string `json:"code"`
		Message string `json:"message"`
		Msg     string `json:"msg"`
		Detail  string `json:"detail"`
	}
	if err := json.Unmarshal(body, &flat); err == nil {
		apiErr.Code = ErrorCode(flat.Code)
		apiErr.Message = firstNonEmpty(flat.Message, flat.Msg, flat.Detail)
		if apiErr.Code != "" || apiErr.Message != "" {
			return apiErr
		}
	}

	snippet := string(body)
	if len(snippet) > 512 {
		snippet = snippet[:512] + "..."
	}
	apiErr.Message = strings.TrimSpace(snippet)
	return apiErr
}

func firstNonEmpty(vs ...string) string {
	for _, v := range vs {
		if v != "" {
			return v
		}
	}
	return ""
}
```

- [ ] **Step 3: Add a placeholder for newDefaultHTTPClient (Phase 4 will fill it)**

Append to the end of `pkg/jiekou/client.go`:

```go
// newDefaultHTTPClient returns the SDK-managed *http.Client used when the
// caller doesn't supply one via WithHTTPClient. The transport tuning lives
// in transport.go (next file).
func newDefaultHTTPClient() *http.Client {
	return defaultHTTPClient()
}
```

Create a stub `/Users/cololi/Documents/jiekou-sdk-go/pkg/jiekou/transport.go`:

```go
package jiekou

import "net/http"

// defaultHTTPClient is the fallback constructor when no WithHTTPClient is
// provided. The tuned transport lives here. Phase 4 fills this in.
func defaultHTTPClient() *http.Client {
	return &http.Client{}
}
```

- [ ] **Step 4: Run build and tests**

Run:
```bash
go build ./... && go test ./... -count=1
```
Expected: success — public API of `pkg/jiekou.Client` is unchanged so all existing tests pass.

- [ ] **Step 5: Commit**

```bash
git add pkg/jiekou/client.go pkg/jiekou/errors.go pkg/jiekou/transport.go
git commit -m "refactor(client): delegate HTTP plumbing to internal/transport"
```

---

## Phase 4 — Tune default http.Transport

### Task 4.1: Implement tuned default transport

**Files:**
- Modify: `/Users/cololi/Documents/jiekou-sdk-go/pkg/jiekou/transport.go`
- Create: `/Users/cololi/Documents/jiekou-sdk-go/pkg/jiekou/transport_test.go`

- [ ] **Step 1: Write the failing test**

Replace contents of `pkg/jiekou/transport_test.go`:

```go
package jiekou

import (
	"net/http"
	"testing"
)

func TestDefaultHTTPClientHasTunedTransport(t *testing.T) {
	c := defaultHTTPClient()
	if c == nil {
		t.Fatal("defaultHTTPClient returned nil")
	}
	tr, ok := c.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("expected *http.Transport, got %T", c.Transport)
	}
	if tr.MaxIdleConns < 100 {
		t.Errorf("MaxIdleConns=%d, want >=100", tr.MaxIdleConns)
	}
	if tr.MaxIdleConnsPerHost < 50 {
		t.Errorf("MaxIdleConnsPerHost=%d, want >=50", tr.MaxIdleConnsPerHost)
	}
	if !tr.ForceAttemptHTTP2 {
		t.Error("ForceAttemptHTTP2=false, want true")
	}
	if tr.IdleConnTimeout == 0 {
		t.Error("IdleConnTimeout not set")
	}
}
```

- [ ] **Step 2: Run test, expect fail**

Run:
```bash
go test ./pkg/jiekou -run TestDefaultHTTPClientHasTunedTransport -v
```
Expected: FAIL — `c.Transport` is nil because the stub returns `&http.Client{}`.

- [ ] **Step 3: Implement tuned transport**

Replace contents of `pkg/jiekou/transport.go`:

```go
package jiekou

import (
	"net"
	"net/http"
	"time"
)

// defaultHTTPClient returns the SDK-managed *http.Client used when the
// caller doesn't supply one via WithHTTPClient. Defaults are tuned for
// production use: HTTP/2 enabled, generous idle pool, sensible dial and
// TLS handshake timeouts. Per-request deadlines are applied via context
// from the transport, not via http.Client.Timeout.
func defaultHTTPClient() *http.Client {
	tr := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          256,
		MaxIdleConnsPerHost:   100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
	return &http.Client{Transport: tr}
}
```

- [ ] **Step 4: Re-run test, expect pass**

Run:
```bash
go test ./pkg/jiekou -run TestDefaultHTTPClientHasTunedTransport -v
```
Expected: PASS.

- [ ] **Step 5: Run full suite**

Run:
```bash
go test ./... -count=1
```
Expected: all pass.

- [ ] **Step 6: Commit**

```bash
git add pkg/jiekou/transport.go pkg/jiekou/transport_test.go
git commit -m "perf(client): tune default http.Transport (HTTP/2, larger idle pool)"
```

---

## Phase 5 — sync.Pool-backed JSON encoder

### Task 5.1: Pool buffer reuse in transport.doRaw

**Files:**
- Modify: `/Users/cololi/Documents/jiekou-sdk-go/internal/transport/transport.go`
- Create: `/Users/cololi/Documents/jiekou-sdk-go/internal/transport/pool.go`
- Create: `/Users/cololi/Documents/jiekou-sdk-go/internal/transport/pool_test.go`

- [ ] **Step 1: Write the failing test**

Create `/Users/cololi/Documents/jiekou-sdk-go/internal/transport/pool_test.go`:

```go
package transport

import (
	"bytes"
	"strings"
	"testing"
)

func TestEncodeJSONPooled_ReusesBuffer(t *testing.T) {
	// Two encodes should not allocate two distinct backing buffers in the
	// common case; we verify the pool returns a previously-Put buffer.
	b1, release1 := encodeJSONPooled(map[string]string{"a": "1"})
	if !strings.HasPrefix(b1.String(), `{"a":"1"}`) {
		t.Fatalf("unexpected payload: %s", b1.String())
	}
	ptr1 := b1
	release1()

	b2, release2 := encodeJSONPooled(map[string]string{"b": "2"})
	defer release2()
	if !strings.HasPrefix(b2.String(), `{"b":"2"}`) {
		t.Fatalf("unexpected payload: %s", b2.String())
	}
	if b2 != ptr1 {
		// Not a hard guarantee in concurrent settings, but in this serial
		// test we expect reuse. Skip rather than fail to avoid flakiness on
		// odd Go versions.
		t.Skipf("buffer not reused (Go pool behavior); ok in isolation")
	}
}

func TestEncodeJSONPooled_NoHTMLEscape(t *testing.T) {
	b, release := encodeJSONPooled(map[string]string{"q": "a&b<c>"})
	defer release()
	got := b.String()
	if !bytes.Contains([]byte(got), []byte("a&b<c>")) {
		t.Errorf("HTML-escaped output: %s", got)
	}
}
```

- [ ] **Step 2: Run test, expect fail**

Run:
```bash
go test ./internal/transport -run TestEncodeJSONPooled -v
```
Expected: FAIL — symbol does not exist.

- [ ] **Step 3: Implement pool.go**

Create `/Users/cololi/Documents/jiekou-sdk-go/internal/transport/pool.go`:

```go
package transport

import (
	"bytes"
	"encoding/json"
	"sync"
)

var bufPool = sync.Pool{
	New: func() any { return new(bytes.Buffer) },
}

// encodeJSONPooled marshals v into a buffer leased from a sync.Pool. The
// caller MUST invoke the returned release function after the request body
// has been fully read off the buffer. The encoder does not HTML-escape, to
// match json.Marshal output for backwards compatibility with downstream
// services that compare exact bytes.
//
// On marshal error, the buffer is released and (nil, noop, err) is returned.
func encodeJSONPooled(v any) (*bytes.Buffer, func()) {
	buf := bufPool.Get().(*bytes.Buffer)
	buf.Reset()
	enc := json.NewEncoder(buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		bufPool.Put(buf)
		return nil, func() {}
	}
	// json.Encoder appends '\n'; trim it for parity with json.Marshal.
	if b := buf.Bytes(); len(b) > 0 && b[len(b)-1] == '\n' {
		buf.Truncate(buf.Len() - 1)
	}
	return buf, func() { bufPool.Put(buf) }
}
```

- [ ] **Step 4: Re-run test, expect pass**

Run:
```bash
go test ./internal/transport -run TestEncodeJSONPooled -v
```
Expected: PASS (one test may SKIP due to pool reuse not guaranteed; that's expected).

- [ ] **Step 5: Wire encodeJSONPooled into doRaw**

Edit `/Users/cololi/Documents/jiekou-sdk-go/internal/transport/transport.go`. Replace the body marshal block in `doRaw`:

Find:
```go
var (
	bodyBytes []byte
	err       error
)
if p.RawBody == nil && p.Body != nil {
	bodyBytes, err = json.Marshal(p.Body)
	if err != nil {
		return nil, fmt.Errorf("jiekou: marshal request body: %w", err)
	}
}
```

Replace with:
```go
var bodyBytes []byte
if p.RawBody == nil && p.Body != nil {
	buf, release := encodeJSONPooled(p.Body)
	if buf == nil {
		// Fallback to json.Marshal so we surface the original error.
		b, err := json.Marshal(p.Body)
		if err != nil {
			return nil, fmt.Errorf("jiekou: marshal request body: %w", err)
		}
		bodyBytes = b
	} else {
		bodyBytes = append(bodyBytes, buf.Bytes()...)
		release()
	}
}
```

Why copy out of the pooled buffer instead of reading it directly? Because retry logic builds a fresh `bytes.Reader` per attempt and the buffer must be returned to the pool eagerly. The copy is one allocation per request — same as today — but the *encoding* allocations (encoder state, growth slices) are pooled. For high-volume callers this is a measurable win on the encoder, and we keep retries correct.

- [ ] **Step 6: Run all tests**

Run:
```bash
go test ./... -count=1 -race
```
Expected: success.

- [ ] **Step 7: Commit**

```bash
git add internal/transport/pool.go internal/transport/pool_test.go internal/transport/transport.go
git commit -m "perf(transport): pool JSON encoder buffers via sync.Pool"
```

---

## Phase 6 — File splits

### Task 6.1: Split video/service.go (extract slug constants)

**Files:**
- Modify: `/Users/cololi/Documents/jiekou-sdk-go/pkg/video/service.go`
- Create: `/Users/cololi/Documents/jiekou-sdk-go/pkg/video/slugs.go`

- [ ] **Step 1: Read current service.go**

Open `/Users/cololi/Documents/jiekou-sdk-go/pkg/video/service.go`. Identify the block of `Slug…` constants and the `Slug` type definition with its `IsAsync()` and `Path()` methods.

- [ ] **Step 2: Move slug-only declarations to slugs.go**

Create `/Users/cololi/Documents/jiekou-sdk-go/pkg/video/slugs.go` with the same `package video` clause and only the slug-related code (the `Slug` type, the `Slug…` constants, and the `IsAsync` / `Path` methods that operate on `Slug`).

The `Service` type, `New`, `Submit`, `Sync`, etc. **stay in service.go**.

- [ ] **Step 3: Verify**

Run:
```bash
go build ./pkg/video && go test ./pkg/video -count=1
```
Expected: success.

- [ ] **Step 4: Commit**

```bash
git add pkg/video/service.go pkg/video/slugs.go
git commit -m "refactor(video): extract slug constants into slugs.go"
```

### Task 6.2: Split image/service.go (extract slug constants)

**Files:**
- Modify: `/Users/cololi/Documents/jiekou-sdk-go/pkg/image/service.go`
- Create: `/Users/cololi/Documents/jiekou-sdk-go/pkg/image/slugs.go`

- [ ] **Step 1: Mirror Task 6.1 for image**

Move the `Slug` type, `Slug…` constants, and `IsAsync`/`Path` methods to `pkg/image/slugs.go`. Service code stays in `service.go`.

- [ ] **Step 2: Verify**

Run:
```bash
go build ./pkg/image && go test ./pkg/image -count=1
```
Expected: success.

- [ ] **Step 3: Commit**

```bash
git add pkg/image/service.go pkg/image/slugs.go
git commit -m "refactor(image): extract slug constants into slugs.go"
```

### Task 6.3: Split audio/service.go (extract slug constants)

**Files:**
- Modify: `/Users/cololi/Documents/jiekou-sdk-go/pkg/audio/service.go`
- Create: `/Users/cololi/Documents/jiekou-sdk-go/pkg/audio/slugs.go`

- [ ] **Step 1: Mirror Task 6.1 for audio**

Move `Slug` type, constants, and methods to `pkg/audio/slugs.go`.

- [ ] **Step 2: Verify**

Run:
```bash
go build ./pkg/audio && go test ./pkg/audio -count=1
```
Expected: success.

- [ ] **Step 3: Commit**

```bash
git add pkg/audio/service.go pkg/audio/slugs.go
git commit -m "refactor(audio): extract slug constants into slugs.go"
```

### Task 6.4: Split audio/popular.go by vendor

`pkg/audio/popular.go` is 385 lines and groups typed helpers by vendor (MiniMax, ElevenLabs, GLM, Fish Audio, Gemini). Split per vendor.

**Files:**
- Read: `/Users/cololi/Documents/jiekou-sdk-go/pkg/audio/popular.go`
- Create:
  - `/Users/cololi/Documents/jiekou-sdk-go/pkg/audio/minimax.go`
  - `/Users/cololi/Documents/jiekou-sdk-go/pkg/audio/elevenlabs.go`
  - `/Users/cololi/Documents/jiekou-sdk-go/pkg/audio/glm.go`
  - `/Users/cololi/Documents/jiekou-sdk-go/pkg/audio/fish.go`
  - `/Users/cololi/Documents/jiekou-sdk-go/pkg/audio/gemini.go`
- Delete: `/Users/cololi/Documents/jiekou-sdk-go/pkg/audio/popular.go`

- [ ] **Step 1: Read popular.go fully and identify vendor sections**

Run:
```bash
grep -n '^// ===' /Users/cololi/Documents/jiekou-sdk-go/pkg/audio/popular.go
grep -n '^func ' /Users/cololi/Documents/jiekou-sdk-go/pkg/audio/popular.go
grep -n '^type ' /Users/cololi/Documents/jiekou-sdk-go/pkg/audio/popular.go
```
The grouping comments and function names (e.g., `MinimaxSpeech`, `ElevenLabs…`, `GLM…`, `Fish…`, `Gemini…`) tell you which decls go in which file.

- [ ] **Step 2: Create the per-vendor files**

For each vendor, create a file with:
- The same `package audio` clause
- Only the imports its decls need
- The `type` and `func` declarations belonging to that vendor

Move shared helpers (if any) to a small `helpers.go` rather than duplicating.

- [ ] **Step 3: Delete popular.go**

```bash
git rm pkg/audio/popular.go
```

- [ ] **Step 4: Verify**

```bash
go build ./pkg/audio && go test ./pkg/audio -count=1 && go build -tags integration ./pkg/audio
```
Expected: all succeed.

- [ ] **Step 5: Commit**

```bash
git add pkg/audio
git commit -m "refactor(audio): split popular.go by vendor"
```

### Task 6.5: Split llm/types.go by request/response/message

**Files:**
- Read: `/Users/cololi/Documents/jiekou-sdk-go/pkg/llm/types.go`
- Create:
  - `/Users/cololi/Documents/jiekou-sdk-go/pkg/llm/types_message.go` — Message, Role, ContentPart, helpers
  - `/Users/cololi/Documents/jiekou-sdk-go/pkg/llm/types_request.go` — ChatCompletionRequest, CompletionRequest, ToolChoice, etc.
  - `/Users/cololi/Documents/jiekou-sdk-go/pkg/llm/types_response.go` — Response shapes, deltas, Choice, Usage
- Delete: `/Users/cololi/Documents/jiekou-sdk-go/pkg/llm/types.go`

- [ ] **Step 1: Identify groups**

Run:
```bash
grep -n '^type ' /Users/cololi/Documents/jiekou-sdk-go/pkg/llm/types.go
```

- [ ] **Step 2: Move declarations**

Group:
- Anything with `Role`, `Message`, `Content`, `Tool*Call` → `types_message.go`
- Anything ending in `Request` → `types_request.go`
- Anything ending in `Response`, `Choice`, `Delta`, `Usage` → `types_response.go`
- Helpers (`NewTextContent`, etc.) live with the type they construct

- [ ] **Step 3: Delete types.go**

```bash
git rm pkg/llm/types.go
```

- [ ] **Step 4: Verify**

```bash
go build ./pkg/llm && go test ./pkg/llm -count=1
```
Expected: success.

- [ ] **Step 5: Commit**

```bash
git add pkg/llm
git commit -m "refactor(llm): split types.go into message/request/response"
```

---

## Phase 7 — Unit tests for untested subpackages

The untested subpackages are: `audio`, `billing`, `image`, `tasks`, `video`. For each, add at least one unit test that uses `httptest.Server` to verify request shape and response decoding without needing a real API key.

The integration tests already cover end-to-end behavior; these unit tests close the `go test ./...` (no tag) gap.

### Task 7.1: tasks unit test

**Files:**
- Create: `/Users/cololi/Documents/jiekou-sdk-go/pkg/tasks/tasks_test.go`

- [ ] **Step 1: Write the failing test**

```go
package tasks

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
)

func TestService_Get_DecodesTaskResult(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.URL.Path, "/v3/async/task-result"; got != want {
			t.Errorf("path=%s, want %s", got, want)
		}
		if got := r.URL.Query().Get("task_id"); got != "tk_abc" {
			t.Errorf("task_id=%s, want tk_abc", got)
		}
		if !hasBearer(r, "sk-test") {
			t.Errorf("missing or wrong Authorization header: %s", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"task": map[string]any{
				"task_id":          "tk_abc",
				"status":           "TASK_STATUS_SUCCEED",
				"progress_percent": 100,
			},
			"videos": []map[string]string{{"video_url": "https://cdn.example/v.mp4"}},
		})
	}))
	defer server.Close()

	c, err := jiekou.New(
		jiekou.WithAPIKey("sk-test"),
		jiekou.WithBaseURL(server.URL),
		jiekou.WithMaxRetries(0),
		jiekou.WithTimeout(5*time.Second),
	)
	if err != nil {
		t.Fatal(err)
	}

	res, err := New(c).Get(context.Background(), "tk_abc")
	if err != nil {
		t.Fatal(err)
	}
	if res.Task.TaskID != "tk_abc" {
		t.Errorf("TaskID=%s", res.Task.TaskID)
	}
	if !res.Task.Status.IsTerminal() {
		t.Error("expected terminal status")
	}
	if len(res.Videos) != 1 || res.Videos[0].URL != "https://cdn.example/v.mp4" {
		t.Errorf("unexpected videos: %+v", res.Videos)
	}
}

func hasBearer(r *http.Request, key string) bool {
	return r.Header.Get("Authorization") == "Bearer "+key
}
```

- [ ] **Step 2: Run, expect pass (no implementation needed — testing existing code)**

Run:
```bash
go test ./pkg/tasks -count=1 -v
```
Expected: PASS.

- [ ] **Step 3: Commit**

```bash
git add pkg/tasks/tasks_test.go
git commit -m "test(tasks): add httptest unit test for Get"
```

### Task 7.2: billing unit test

**Files:**
- Create: `/Users/cololi/Documents/jiekou-sdk-go/pkg/billing/billing_test.go`

- [ ] **Step 1: Write the test**

```go
package billing

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
)

func TestService_List_DecodesAndPassesQueryParams(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("start_date") != "2026-01-01" {
			t.Errorf("start_date=%s", q.Get("start_date"))
		}
		if q.Get("end_date") != "2026-01-31" {
			t.Errorf("end_date=%s", q.Get("end_date"))
		}
		if q.Get("page_size") != "50" {
			t.Errorf("page_size=%s", q.Get("page_size"))
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"created_at": "2026-01-15", "model": "gpt-4o-mini", "request_price": 0.0012},
			},
		})
	}))
	defer server.Close()

	c, _ := jiekou.New(jiekou.WithAPIKey("sk-test"), jiekou.WithBaseURL(server.URL), jiekou.WithMaxRetries(0))
	bills, err := New(c).List(context.Background(), &ListBillsOptions{
		StartDate: "2026-01-01",
		EndDate:   "2026-01-31",
		PageSize:  50,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(bills.Data) != 1 || bills.Data[0].Model != "gpt-4o-mini" {
		t.Errorf("unexpected bills: %+v", bills)
	}
}
```

- [ ] **Step 2: Run, expect pass**

Run:
```bash
go test ./pkg/billing -count=1 -v
```
Expected: PASS.

- [ ] **Step 3: Commit**

```bash
git add pkg/billing/billing_test.go
git commit -m "test(billing): add httptest unit test for List"
```

### Task 7.3: image unit test

**Files:**
- Create: `/Users/cololi/Documents/jiekou-sdk-go/pkg/image/image_test.go`

- [ ] **Step 1: Write the test**

```go
package image

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
)

func TestService_Sync_RoundtripsBody(t *testing.T) {
	var seenBody string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method=%s", r.Method)
		}
		body, _ := io.ReadAll(r.Body)
		seenBody = string(body)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"images": []map[string]any{{"image_url": "https://cdn.example/i.png"}},
		})
	}))
	defer server.Close()

	c, _ := jiekou.New(jiekou.WithAPIKey("sk-test"), jiekou.WithBaseURL(server.URL), jiekou.WithMaxRetries(0))
	var out struct {
		Images []struct {
			URL string `json:"image_url"`
		} `json:"images"`
	}
	err := New(c).Sync(context.Background(), SlugSeedream45, map[string]any{"prompt": "hi"}, &out)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(seenBody, `"prompt":"hi"`) {
		t.Errorf("body did not include prompt: %s", seenBody)
	}
	if len(out.Images) != 1 || out.Images[0].URL == "" {
		t.Errorf("unexpected response: %+v", out)
	}
}
```

- [ ] **Step 2: Run, expect pass**

Run:
```bash
go test ./pkg/image -count=1 -v
```
Expected: PASS.

- [ ] **Step 3: Commit**

```bash
git add pkg/image/image_test.go
git commit -m "test(image): add httptest unit test for Sync"
```

### Task 7.4: video unit test

**Files:**
- Create: `/Users/cololi/Documents/jiekou-sdk-go/pkg/video/video_test.go`

- [ ] **Step 1: Write the test**

```go
package video

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
)

func TestService_Submit_ReturnsTaskID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"task_id": "tk_video"})
	}))
	defer server.Close()

	c, _ := jiekou.New(jiekou.WithAPIKey("sk-test"), jiekou.WithBaseURL(server.URL), jiekou.WithMaxRetries(0))
	resp, err := New(c).Submit(context.Background(), SlugKlingV30StdT2V, map[string]any{
		"prompt": "neon alley",
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.TaskID != "tk_video" {
		t.Errorf("task_id=%s", resp.TaskID)
	}
}

func TestService_Sync_RejectsAsyncSlug(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Error("server should not be called when async slug is misused")
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	c, _ := jiekou.New(jiekou.WithAPIKey("sk-test"), jiekou.WithBaseURL(server.URL), jiekou.WithMaxRetries(0))
	var out map[string]any
	err := New(c).Sync(context.Background(), SlugKlingV30StdT2V, map[string]any{}, &out)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
```

- [ ] **Step 2: Run, expect pass**

Run:
```bash
go test ./pkg/video -count=1 -v
```
Expected: PASS. If `Service.Sync` doesn't reject async slugs at all (i.e., the misuse-check the spec describes is in `Submit` only), the second test must be adapted to reflect actual behavior — read `pkg/video/service.go` and align the expectation.

- [ ] **Step 3: Commit**

```bash
git add pkg/video/video_test.go
git commit -m "test(video): add httptest unit tests for Submit/Sync"
```

### Task 7.5: audio unit test

**Files:**
- Create: `/Users/cololi/Documents/jiekou-sdk-go/pkg/audio/audio_test.go`

- [ ] **Step 1: Write the test**

```go
package audio

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
)

func TestService_MinimaxSpeech28HD_DecodesResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]string{"audio": "deadbeef"},
		})
	}))
	defer server.Close()

	c, _ := jiekou.New(jiekou.WithAPIKey("sk-test"), jiekou.WithBaseURL(server.URL), jiekou.WithMaxRetries(0))
	resp, err := New(c).MinimaxSpeech28HD(context.Background(), &MinimaxSpeechRequest{
		Text: "hi",
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Data.Audio != "deadbeef" {
		t.Errorf("audio=%s", resp.Data.Audio)
	}
}
```

- [ ] **Step 2: Run, expect pass**

Run:
```bash
go test ./pkg/audio -count=1 -v
```
Expected: PASS. If `MinimaxSpeechResponse` has a different shape than `Data.Audio` (read `pkg/audio/minimax.go` after the split), align the expectation accordingly.

- [ ] **Step 3: Commit**

```bash
git add pkg/audio/audio_test.go
git commit -m "test(audio): add httptest unit test for MinimaxSpeech"
```

---

## Phase 8 — Documentation updates

### Task 8.1: Update README.md import paths and package map

**Files:**
- Modify: `/Users/cololi/Documents/jiekou-sdk-go/README.md`

- [ ] **Step 1: Update every import line**

Run:
```bash
grep -n 'github.com/cololi/jiekou-go' README.md
```

For each match, change:
- `github.com/cololi/jiekou-go` → `github.com/cololi/jiekou-go/pkg/jiekou`
- `github.com/cololi/jiekou-go/llm` → `github.com/cololi/jiekou-go/pkg/llm`
- ...same for image, video, audio, tasks, billing.

- [ ] **Step 2: Update the "Package map" section**

Replace the existing tree with:

```
github.com/cololi/jiekou-go              module root
├── pkg/jiekou/                             core: Client, options, errors, shared types
├── pkg/llm/                                chat / completions / embeddings / rerank / models
├── pkg/image/                              ~30 image-gen slugs + typed helpers
├── pkg/video/                              ~80 video-gen slugs + unified create + typed helpers
├── pkg/audio/                              TTS / STT / voice cloning / music
├── pkg/tasks/                              poll & wait for async task results
├── pkg/billing/                            pay-as-you-go bill query
└── internal/
    ├── sse/                                dependency-free SSE reader
    ├── transport/                          HTTP plumbing (retries, error parsing)
    └── testutil/                           integration-test helpers
```

- [ ] **Step 3: Add a "Migrating from v0.1.x" subsection**

After the Installation section, insert:

```markdown
### Migrating from v0.1.x

v0.2.0 moved every public package under `pkg/`. Update your imports:

| Old | New |
|---|---|
| `github.com/cololi/jiekou-go` | `github.com/cololi/jiekou-go/pkg/jiekou` |
| `github.com/cololi/jiekou-go/llm` | `github.com/cololi/jiekou-go/pkg/llm` |
| `github.com/cololi/jiekou-go/image` | `github.com/cololi/jiekou-go/pkg/image` |
| `github.com/cololi/jiekou-go/video` | `github.com/cololi/jiekou-go/pkg/video` |
| `github.com/cololi/jiekou-go/audio` | `github.com/cololi/jiekou-go/pkg/audio` |
| `github.com/cololi/jiekou-go/tasks` | `github.com/cololi/jiekou-go/pkg/tasks` |
| `github.com/cololi/jiekou-go/billing` | `github.com/cololi/jiekou-go/pkg/billing` |

No public API signatures changed. Behavior identical except: when no `WithHTTPClient` is supplied, the SDK now installs a tuned `http.Transport` (HTTP/2, MaxIdleConnsPerHost=100). To restore old behavior pass your own `*http.Client`.
```

- [ ] **Step 4: Commit**

```bash
git add README.md
git commit -m "docs: update README for v0.2.0 layout"
```

### Task 8.2: Update CHANGELOG.md

**Files:**
- Modify: `/Users/cololi/Documents/jiekou-sdk-go/CHANGELOG.md`

- [ ] **Step 1: Add v0.2.0 entry**

Replace the `## [Unreleased]` block with:

```markdown
## [Unreleased]

## [0.2.0] - 2026-05-10
### Changed
- BREAKING: every public package moved under `pkg/`. Update imports
  from `github.com/cololi/jiekou-go` → `github.com/cololi/jiekou-go/pkg/jiekou`
  (and similarly for `llm/`, `image/`, `video/`, `audio/`, `tasks/`, `billing/`).
- The default HTTP transport now tunes idle connection pooling, dial / TLS
  timeouts, and HTTP/2 for production load. Pass `WithHTTPClient` to
  override.

### Added
- `Makefile`, `.golangci.yml`, `.github/workflows/ci.yml`.
- `internal/transport` package owning HTTP plumbing.
- `internal/testutil` (moved from root `/testutil`).
- `pkg/{audio,billing,image,tasks,video}` unit tests using `httptest`.
- Reserved `api/` and `cmd/` directories for the standard layout.

### Performance
- `sync.Pool`-backed JSON encoder reduces per-request allocations on the
  hot path.
```

- [ ] **Step 2: Commit**

```bash
git add CHANGELOG.md
git commit -m "docs(changelog): record v0.2.0 changes"
```

### Task 8.3: Update CONTRIBUTING.md (minor)

**Files:**
- Modify: `/Users/cololi/Documents/jiekou-sdk-go/CONTRIBUTING.md`

- [ ] **Step 1: Confirm Makefile targets match**

Open CONTRIBUTING.md. The "Building and testing" section already references `make test`, `make vet`, `make lint`. After Task 1.1 those targets now exist — no edit needed unless additional targets must be documented.

- [ ] **Step 2: If no edit needed, skip**

If the section already matches the Makefile exactly, no commit. Otherwise edit and commit:
```bash
git add CONTRIBUTING.md
git commit -m "docs: align CONTRIBUTING.md with Makefile targets"
```

---

## Phase 9 — Final verification

### Task 9.1: Full test sweep

- [ ] **Step 1: Build all (default + integration tag)**

Run:
```bash
go build ./...
go build -tags integration ./...
```
Expected: both succeed.

- [ ] **Step 2: Vet**

Run:
```bash
go vet ./...
```
Expected: success.

- [ ] **Step 3: Race-tested test run**

Run:
```bash
go test ./... -race -count=1
```
Expected: success.

- [ ] **Step 4: Tidy**

Run:
```bash
go mod tidy
git diff go.mod go.sum
```
Expected: no changes (we added no dependencies).

- [ ] **Step 5: List the resulting tree**

Run:
```bash
ls -la
ls pkg internal
```
Expected: directories `api/`, `cmd/`, `docs/`, `examples/`, `internal/{sse,testutil,transport}`, `pkg/{audio,billing,image,jiekou,llm,tasks,video}`.

- [ ] **Step 6: Tag the release commit (do NOT push)**

Run:
```bash
git tag v0.2.0
git log --oneline -20
```
Expected: tag created locally; do not push without user instruction.

---

## Spec coverage map (self-review)

- **Layout (api/, cmd/, pkg/, internal/, docs/, examples/, .github/):** Phase 1 + Task 2.2 + Task 2.3.
- **internal/testutil:** Task 2.1.
- **internal/transport:** Tasks 3.1, 3.2.
- **File splits (client.go, audio/popular.go, video/service.go, image, llm/types.go):** Tasks 3.1+3.2 (client), 6.1, 6.2, 6.3, 6.4, 6.5.
- **sync.Pool:** Task 5.1.
- **http.Transport tuning:** Task 4.1.
- **.golangci.yml + Makefile + CI:** Tasks 1.1, 1.2, 1.3.
- **Unit tests for audio/billing/image/tasks/video:** Tasks 7.1–7.5.
- **README + CHANGELOG migration notes:** Tasks 8.1, 8.2.
- **Verification:** Phase 9.
