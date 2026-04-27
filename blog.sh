#!/bin/bash

# Detect platform and run appropriate binary
case "$(uname -s)" in
    Darwin)
        case "$(uname -m)" in
            arm64)  ./bin/blog-macos-arm64 "$@" ;;
            x86_64) ./bin/blog-macos-intel64 "$@" ;;
        esac ;;
    Linux)   ./bin/blog-linux-amd64 "$@" ;;
    MINGW*|MSYS*|CYGWIN*) ./bin/blog-windows-amd64.exe "$@" ;;
    *)       echo "Unsupported platform" && exit 1 ;;
esac