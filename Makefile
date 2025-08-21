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
	@echo "  build      - Build the cg binary"
	@echo "  test       - Run all tests"
	@echo "  fmt        - Format Go code"
	@echo "  vet        - Run go vet"
	@echo "  install    - Install to GOPATH/bin"
	@echo "  clean      - Remove build artifacts"
	@echo "  check      - Run fmt, vet, and test"
	@echo "  release    - Build optimized binary"
	@echo "  smoke-test - Quick functional test"
	@echo "  dev        - Development workflow (fmt, vet, test, build)"
	@echo "  help       - Show this help"
