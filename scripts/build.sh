#!/bin/bash

set -e

VERSION=${1:-"dev"}
PLATFORMS="linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64"

mkdir -p bin

for platform in $PLATFORMS; do
    GOOS=${platform%/*}
    GOARCH=${platform#*/}

    output="bin/lightup-${GOOS}-${GOARCH}"
    if [ "$GOOS" = "windows" ]; then
        output="${output}.exe"
    fi

    echo "Building for $GOOS/$GOARCH..."
    if [ -d "examples/basic_usage" ]; then
        GOOS=$GOOS GOARCH=$GOARCH go build -ldflags="-s -w" -o "$output" ./examples/basic_usage
    else
        echo "Warning: examples/basic_usage not found, skipping..."
    fi
done

echo "Build complete (version: $VERSION). Binaries in bin/"
