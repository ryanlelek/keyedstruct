# `make help` lists the targets. Recipes run with plain sh, not bash.

.DEFAULT_GOAL := build

BINARIES := keyedstruct
OUT      := dist
MODULE   := $(shell awk '/^module /{print $$2; exit}' go.mod)

# Per-package coverage floors ("<pkg>:<min %>", "." is the module root). Raise
# them as coverage rises; never lower them.
COVERAGE_BASELINES := .:100.0 cmd/keyedstruct:100.0 \
                      plugin:100.0 internal/version:100.0

GOLANGCI_LINT := github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0
GOVULNCHECK   := golang.org/x/vuln/cmd/govulncheck@v1.9.0

.PHONY: build install test coverage check vuln fix clean help

## build: Build every binary into dist/, statically linked (no cgo)
build:
	@set -eu; \
	mkdir -p "$(OUT)"; \
	for b in $(BINARIES); do \
	  CGO_ENABLED=0 go build -trimpath -o "$(OUT)/$${b}" "./cmd/$${b}"; \
	done

## install: go install every binary into GOBIN, statically linked (no cgo)
install:
	@CGO_ENABLED=0 go install -trimpath $(addprefix ./cmd/,$(BINARIES))

## test: Run the tests with the race detector
test:
	@go test -race -count=1 ./...

## coverage: Run the tests with the race detector; fail if a package drops below its floor
# Output goes to a file, not through tee: sh has no pipefail, so a pipe would
# hide a failing test.
coverage:
	@set -eu; \
	mkdir -p "$(OUT)"; \
	go test -race -count=1 -cover ./... > "$(OUT)/coverage.txt" 2>&1 || { cat "$(OUT)/coverage.txt"; exit 1; }; \
	cat "$(OUT)/coverage.txt"; \
	rc=0; \
	for entry in $(COVERAGE_BASELINES); do \
	  pkg=$${entry%:*}; min=$${entry#*:}; \
	  if [ "$${pkg}" = . ]; then path="$(MODULE)"; else path="$(MODULE)/$${pkg}"; fi; \
	  actual=$$(awk -v want="$${path}" '$$1 == want || $$2 == want' "$(OUT)/coverage.txt" \
	    | grep -oE 'coverage: [0-9.]+%' | grep -oE '[0-9.]+' || true); \
	  if [ -z "$${actual}" ]; then echo "FAIL: no coverage for $${pkg}"; rc=1; \
	  elif awk "BEGIN { exit !($${actual} < $${min}) }"; then echo "FAIL: $${pkg} $${actual}% < $${min}%"; rc=1; \
	  else echo "ok:   $${pkg} $${actual}% (floor $${min}%)"; fi; \
	done; \
	exit $${rc}

## check: gofmt, go mod tidy, go vet for Linux, Windows and macOS, golangci-lint, govulncheck
check:
	@set -eu; \
	unformatted="$$(gofmt -l .)"; \
	if [ -n "$${unformatted}" ]; then echo "gofmt needed:"; echo "$${unformatted}"; exit 1; fi; \
	go mod tidy -diff; \
	for os in linux windows darwin; do GOOS=$${os} go vet ./...; done; \
	go run $(GOLANGCI_LINT) run ./...; \
	go run $(GOVULNCHECK) ./...

## vuln: Report known vulnerabilities in the code's dependencies and Go version
vuln:
	@go run $(GOVULNCHECK) ./...

## fix: Rewrite this repo's unkeyed struct literals into keyed form
fix:
	@go run ./cmd/keyedstruct -fix ./...

## clean: Remove build and test output
clean:
	@rm -rf "$(OUT)"

## help: List targets
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/^## /  /'
