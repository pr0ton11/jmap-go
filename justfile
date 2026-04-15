# jmap-go justfile
# Install just: https://github.com/casey/just

# ─── Default ───────────────────────────────────────────────────────────────────

# Run lint, test, then build
default: lint test build

# ─── Build ─────────────────────────────────────────────────────────────────────

# Build all packages
build:
    go build ./...

# ─── Test ──────────────────────────────────────────────────────────────────────

# Run all tests with race detector
test:
    go test -race -count=1 ./...

# Run a single test by name: just test-single TestIDValid
test-single NAME:
    go test -race -count=1 -run {{NAME}} ./...

# Run tests with verbose output
test-verbose:
    go test -race -count=1 -v ./...

# Run tests with coverage report
test-coverage:
    go test -race -count=1 -coverprofile=coverage.out ./...
    go tool cover -html=coverage.out -o coverage.html
    @echo "Coverage report: coverage.html"

# ─── Coverage ──────────────────────────────────────────────────────────────────

# Run tests and print coverage summary
coverage:
    go test -race -coverprofile=coverage.out ./...
    go tool cover -func=coverage.out

# Run tests and open coverage in browser
coverage-html:
    go test -race -coverprofile=coverage.out ./...
    go tool cover -html=coverage.out

# ─── Lint ──────────────────────────────────────────────────────────────────────

# Run all linters (fmt, vet, fix, golangci-lint)
lint: fmt vet fix
    @if command -v golangci-lint >/dev/null 2>&1; then \
        golangci-lint run ./...; \
    else \
        echo "golangci-lint not installed — skipping (install: https://golangci-lint.run/welcome/install/)"; \
    fi

# Run golangci-lint with auto-fix
lint-fix:
    golangci-lint run --fix ./...

# Format all Go source files
fmt:
    gofmt -l -w .

# Run go vet
vet:
    go vet ./...

# Run go fix
fix:
    go fix ./...

# ─── Security ─────────────────────────────────────────────────────────────────

# Run govulncheck for known vulnerabilities
vulncheck:
    @if command -v govulncheck >/dev/null 2>&1; then \
        govulncheck ./...; \
    else \
        echo "govulncheck not installed — skipping (install: go install golang.org/x/vuln/cmd/govulncheck@latest)"; \
    fi

# ─── Module ───────────────────────────────────────────────────────────────────

# Tidy module dependencies
tidy:
    go mod tidy

# ─── CI gate ──────────────────────────────────────────────────────────────────

# Run all checks (lint, test with race, vulncheck)
check: lint test vulncheck

# ─── Clean ─────────────────────────────────────────────────────────────────────

# Remove build artifacts
clean:
    rm -f coverage.out coverage.html
