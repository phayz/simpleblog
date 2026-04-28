#!/bin/bash
set -e

# Configurable variables
BINARY_NAME="blog"
OUTPUT_PATH=".."
BUILD_FLAGS="-s -w"

# Platform list (OS:ARCH format)
PLATFORMS=(
  "linux:amd64"
  "darwin:arm64"
  # "darwin:amd64"
  # "windows:amd64"
)

# Parse flags
BUILD_ALL=false
while [[ $# -gt 0 ]]; do
  case "$1" in
    -a|--all) BUILD_ALL=true; shift ;;
    *) shift ;;
  esac
done

# Detect current platform
detect_platform() {
  local os arch
  case "$(uname -s)" in
    Darwin)  os="darwin" ;;
    Linux)   os="linux" ;;
    MINGW*|MSYS*|CYGWIN*) os="windows" ;;
  esac
  case "$(uname -m)" in
    arm64)  arch="arm64" ;;
    x86_64|AMD64) arch="amd64" ;;
  esac
  echo "${os}:${arch}"
}

# Build function
build_platform() {
  local os=$1 arch=$2
  local output="${OUTPUT_PATH}/${BINARY_NAME}-${PLATFORM}"
  [ "$os" = "windows" ] && output="${output}.exe"

  echo "Building for ${os}-${arch}..."
  GOOS="$os" GOARCH="$arch" CGO_ENABLED=0 go build -ldflags="${BUILD_FLAGS}" -o "$output" .
}

if [ "$BUILD_ALL" = true ]; then
  for platform in "${PLATFORMS[@]}"; do
    build_platform "${platform%%:*}" "${platform##*:}"
  done
else
  platform=$(detect_platform)
  build_platform "${platform%%:*}" "${platform##*:}"
fi

echo "Build complete."
ls -lh "${OUTPUT_PATH}/${BINARY_NAME}"*