# jmap-go justfile
# Install just: https://github.com/casey/just

go_cache := env_var_or_default("GOCACHE", "/tmp/jmap-go-build-cache")
golangci_lint_cache := env_var_or_default("GOLANGCI_LINT_CACHE", "/tmp/jmap-go-golangci-lint-cache")

# ─── Default ───────────────────────────────────────────────────────────────────

# Run lint, test, then build
default: lint test build

# ─── Build ─────────────────────────────────────────────────────────────────────

# Build all packages
build:
    GOCACHE={{go_cache}} go build ./...

# ─── Test ──────────────────────────────────────────────────────────────────────

# Run all tests with race detector
test:
    GOCACHE={{go_cache}} go test -race -count=1 ./...

# Run a single test by name: just test-single TestIDValid
test-single NAME:
    GOCACHE={{go_cache}} go test -race -count=1 -run {{NAME}} ./...

# Run tests with verbose output
test-verbose:
    GOCACHE={{go_cache}} go test -race -count=1 -v ./...

# Run tests with coverage report
test-coverage:
    GOCACHE={{go_cache}} go test -race -count=1 -coverprofile=coverage.out ./...
    GOCACHE={{go_cache}} go tool cover -html=coverage.out -o coverage.html
    @echo "Coverage report: coverage.html"

# ─── Coverage ──────────────────────────────────────────────────────────────────

# Run tests and print coverage summary
coverage:
    GOCACHE={{go_cache}} go test -race -coverprofile=coverage.out ./...
    GOCACHE={{go_cache}} go tool cover -func=coverage.out

# Fail if total coverage is below 80%
coverage-check:
    GOCACHE={{go_cache}} go test -coverprofile=coverage.out ./...
    @coverage="$(GOCACHE={{go_cache}} go tool cover -func=coverage.out | awk '/^total:/ { gsub(/%/, "", $3); print $3 }')"; \
    awk -v coverage="$coverage" 'BEGIN { \
        if (coverage < 80.0) { \
            printf("coverage %.1f%% is below 80.0%%\n", coverage); \
            exit 1; \
        } \
        printf("coverage %.1f%% meets 80.0%% threshold\n", coverage); \
    }'

# Run tests and open coverage in browser
coverage-html:
    GOCACHE={{go_cache}} go test -race -coverprofile=coverage.out ./...
    GOCACHE={{go_cache}} go tool cover -html=coverage.out

# ─── Lint ──────────────────────────────────────────────────────────────────────

# Run all linters (gofmt check, go vet, optional golangci-lint)
lint: fmt-check vet
    @if command -v golangci-lint >/dev/null 2>&1; then \
        GOCACHE={{go_cache}} GOLANGCI_LINT_CACHE={{golangci_lint_cache}} golangci-lint run ./...; \
    else \
        echo "golangci-lint not installed — skipping (install: https://golangci-lint.run/welcome/install/)"; \
    fi

# Run golangci-lint with auto-fix
lint-fix:
    GOCACHE={{go_cache}} GOLANGCI_LINT_CACHE={{golangci_lint_cache}} golangci-lint run --fix ./...

# Check Go source formatting
fmt-check:
    @files="$(gofmt -l .)"; \
    if [ -n "$files" ]; then \
        echo "$files"; \
        echo "Run 'just fmt' to format Go source files."; \
        exit 1; \
    fi

# Format all Go source files
fmt:
    gofmt -l -w .

# Run go vet
vet:
    GOCACHE={{go_cache}} go vet ./...

# Run go fix
fix:
    GOCACHE={{go_cache}} go fix ./...

# ─── Security ─────────────────────────────────────────────────────────────────

# Run govulncheck for known vulnerabilities
vulncheck:
    @if command -v govulncheck >/dev/null 2>&1; then \
        GOCACHE={{go_cache}} govulncheck ./...; \
    else \
        echo "govulncheck not installed — skipping (install: go install golang.org/x/vuln/cmd/govulncheck@latest)"; \
    fi

# ─── Module ───────────────────────────────────────────────────────────────────

# Tidy module dependencies
tidy:
    GOCACHE={{go_cache}} go mod tidy

# ─── CI gate ──────────────────────────────────────────────────────────────────

# Run all checks (lint, test with race, coverage, vulncheck)
check: lint test coverage-check vulncheck

# ─── Clean ─────────────────────────────────────────────────────────────────────

# Remove build artifacts
clean:
    rm -f coverage.out coverage.html
