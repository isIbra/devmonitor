#!/bin/bash

# DevMonitor Build Script
# Builds a production-ready binary with optimizations

set -e

echo "🔨 Building DevMonitor..."

# Build info
VERSION="1.0.0"
BUILD_TIME=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
GIT_COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# Build flags for optimization
LDFLAGS="-s -w -X main.Version=${VERSION} -X main.BuildTime=${BUILD_TIME} -X main.GitCommit=${GIT_COMMIT}"

# Build for current macOS architecture
echo "📦 Building for macOS (current architecture)..."

# Build optimized binary
go build -ldflags "${LDFLAGS}" -o dist/devmonitor ./src

echo "✅ Build complete!"
echo ""
echo "📁 Output files:"
echo "  dist/devmonitor              (Optimized binary)"
echo ""
echo "🚀 Usage:"
echo "  ./dist/devmonitor"
echo ""

# Display binary info
echo "📊 Binary info:"
file dist/devmonitor
ls -lh dist/devmonitor

echo ""
echo "🎉 DevMonitor v${VERSION} ready for distribution!"