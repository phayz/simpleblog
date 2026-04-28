#!/bin/bash
set -e

# Build with optimizations
cd src

# Build binaries
echo "Building binaries.."

echo "Building for Linux"
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -trimpath -o ../bin/blog-linux-amd64 .

# echo "Building for macOS Intel"
# GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -trimpath -o ../bin/blog-macos-amd64 .

echo "Building for macOS Apple Silicon"
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="-s -w" -trimpath -o ../bin/blog-macos-arm64 .

# echo "Building for Windows(64-bit)"
# GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -trimpath -o ../bin/blog-windows-amd64 .

echo "Builds complete."
ls -lh ../bin/blog-*