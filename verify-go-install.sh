#!/bin/sh

set -eu

echo "Checking Go installation..."

if ! command -v go >/dev/null 2>&1; then
    echo "FAIL: Go executable was not found."
    exit 1
fi

if ! go version >/dev/null 2>&1; then
    echo "FAIL: Go version command failed."
    exit 1
fi

if [ -z "$(go env GOROOT)" ]; then
    echo "FAIL: GOROOT is not configured."
    exit 1
fi

if [ -z "$(go env GOPATH)" ]; then
    echo "FAIL: GOPATH is not configured."
    exit 1
fi

echo "PASS: Go executable is available."
echo "PASS: Go version command works."
echo "PASS: GOROOT is configured."
echo "PASS: GOPATH is configured."
echo "Go environment verification completed."