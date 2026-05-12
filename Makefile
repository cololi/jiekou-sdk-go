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
