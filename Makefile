.PHONY: build test clean install fmt vet

# Default target
all: build

# Build the binary
build:
	go build -o cg ./cmd/cg

# Run tests
test:
	go test ./...

# Format code
fmt:
	go fmt ./...

# Vet code
vet:
	go vet ./...

# Install to GOPATH/bin
install:
	go install ./cmd/cg

# Clean build artifacts
clean:
	rm -f cg

# Run all checks
check: fmt vet test

# Build for release (with optimizations)
release:
	CGO_ENABLED=0 go build -ldflags="-w -s" -o cg ./cmd/cg

# Build for multiple platforms
release-all:
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags="-w -s" -o cg-darwin-amd64 ./cmd/cg
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -ldflags="-w -s" -o cg-darwin-arm64 ./cmd/cg
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o cg-linux-amd64 ./cmd/cg

# Create GitHub release
github-release: release-all
	@echo "Manual steps for GitHub release:"
	@echo "1. Create a new release on GitHub"
	@echo "2. Upload the binaries: cg-*"
	@echo "3. Update the Homebrew formula with new SHA256"

# Quick smoke test (requires rg to be installed)
smoke-test: build
	@echo "Running smoke test..."
	@export XDG_STATE_HOME="/tmp/cgvg-test-$$$$" && \
	./cg --help > /dev/null && \
	echo "✓ Help works" && \
	./cg -t go "func" > /dev/null 2>&1; \
	if [ $$? -eq 0 ] || [ $$? -eq 1 ]; then \
		echo "✓ Search works (exit code 0 or 1 is expected)"; \
	else \
		echo "✗ Search failed with unexpected exit code"; \
		exit 1; \
	fi && \
	echo "✓ Smoke test passed"

# Development workflow
dev: fmt vet test build

# Show help
help:
	@echo "Available targets:"
	@echo "  build        - Build the cg binary"
	@echo "  test         - Run all tests"
	@echo "  fmt          - Format Go code"
	@echo "  vet          - Run go vet"
	@echo "  install      - Install to GOPATH/bin"
	@echo "  clean        - Remove build artifacts"
	@echo "  check        - Run fmt, vet, and test"
	@echo "  release      - Build optimized binary"
	@echo "  release-all  - Build for multiple platforms"
	@echo "  github-release - Show steps for GitHub release"
	@echo "  smoke-test   - Quick functional test"
	@echo "  dev          - Development workflow (fmt, vet, test, build)"
	@echo "  help         - Show this help"
