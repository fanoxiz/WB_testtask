#!/usr/bin/env bash

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TARGET_DIR="$SCRIPT_DIR"

if [ -n "$1" ]; then
  TARGET_DIR="$SCRIPT_DIR/$1"
fi

if [ ! -d "$TARGET_DIR" ]; then
  echo "Directory '$1' does not exist at level of script"
  exit 1
fi

cd "$TARGET_DIR"
go test -v ./...
gofmt -w .
golangci-lint run --fix

echo "========"
echo "[ Done ]"