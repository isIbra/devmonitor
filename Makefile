.PHONY: build install clean test release

# Build info
VERSION ?= 1.0.0
BUILD_TIME := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
GIT_COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# Build flags
LDFLAGS := -s -w -X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME) -X main.GitCommit=$(GIT_COMMIT)

# Default target
build: dist/devmonitor

# Build the binary
dist/devmonitor:
	@echo "🔨 Building DevMonitor v$(VERSION)..."
	@mkdir -p dist
	go build -ldflags "$(LDFLAGS)" -o dist/devmonitor .
	@echo "✅ Build complete: dist/devmonitor"

# Install locally (for development)
install: build
	@echo "📦 Installing DevMonitor..."
	cp dist/devmonitor /usr/local/bin/devmonitor
	@echo "✅ Installed to /usr/local/bin/devmonitor"

# Clean build artifacts
clean:
	@echo "🧹 Cleaning..."
	rm -rf dist/
	@echo "✅ Clean complete"

# Test the application
test:
	@echo "🧪 Running tests..."
	go test ./...
	@echo "✅ Tests passed"

# Release build with all architectures
release:
	@echo "🚀 Building release binaries..."
	@mkdir -p dist
	
	# macOS Intel
	GOOS=darwin GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o dist/devmonitor-darwin-amd64 .
	
	# macOS Apple Silicon
	GOOS=darwin GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o dist/devmonitor-darwin-arm64 .
	
	# Create universal binary
	lipo -create -output dist/devmonitor-darwin-universal dist/devmonitor-darwin-amd64 dist/devmonitor-darwin-arm64
	
	@echo "✅ Release binaries created:"
	@ls -la dist/devmonitor-darwin-*

# Development targets
dev: build
	./dist/devmonitor

fmt:
	go fmt ./...

mod:
	go mod tidy
	go mod download