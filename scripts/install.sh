#!/bin/bash
set -e

INSTALL_DIR="${HOME}/.local/bin"
mkdir -p "$INSTALL_DIR"

echo "Building crn..."
go build -o crn ./cmd/crn/

echo "Installing to ${INSTALL_DIR}/crn..."
cp crn "$INSTALL_DIR/crn"

echo "Done. Make sure ${INSTALL_DIR} is in your PATH."
