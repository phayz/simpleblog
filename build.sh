#!/bin/bash

# if [ -z "$1" ]; then
#     echo "Usage: $0 <app_name>"
#     echo "Example: $0 ./cmd/blog"
#     exit 1
# fi

APP_NAME="./cmd/blog"
OUTPUT_DIR="bin"
BASE_NAME=$(basename "$APP_NAME")

# Create output directory
mkdir -p "$OUTPUT_DIR"

declare -a BUILDS=(
    "darwin:arm64:macos-arm64"
    "darwin:amd64:macos-intel64"
    "windows:amd64:windows-amd64.exe"
    "linux:amd64:linux-amd64"
)

echo "Building $BASE_NAME from $APP_NAME"
echo "Output directory: $OUTPUT_DIR"
echo "----------------------------------------"

for build in "${BUILDS[@]}"; do
    IFS=':' read -r os arch output <<< "$build"
    
    echo "Building for $os $arch..."
    GOOS=$os GOARCH=$arch go build \
        -ldflags="-s -w" \
        -o "$OUTPUT_DIR/${BASE_NAME}-$output" \
        "$APP_NAME"
    
    if [ $? -eq 0 ]; then
        size=$(ls -lh "$OUTPUT_DIR/${BASE_NAME}-$output" | awk '{print $5}')
        echo "✓ $os $arch build complete (size: $size)"
    else
        echo "✗ $os $arch build failed"
    fi
done

echo "----------------------------------------"
echo "Build complete! Binaries in '$OUTPUT_DIR':"
ls -lh "$OUTPUT_DIR"