#!/bin/bash
set -e

# cgvg installer script
# Usage: curl -sSL https://raw.githubusercontent.com/dcai/cgvg/main/install.sh | bash

REPO="dcai/cgvg"
BINARY_NAME="cg"
INSTALL_DIR="/usr/local/bin"

# Detect OS and architecture
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)

case $ARCH in
    x86_64) ARCH="amd64" ;;
    arm64|aarch64) ARCH="arm64" ;;
    *) echo "Unsupported architecture: $ARCH"; exit 1 ;;
esac

# Check if Go is available for building
if command -v go >/dev/null 2>&1; then
    echo "🔧 Building cgvg from source..."
    
    # Create temporary directory
    TEMP_DIR=$(mktemp -d)
    cd "$TEMP_DIR"
    
    # Clone and build
    git clone "https://github.com/${REPO}.git" .
    go build -o "$BINARY_NAME" ./cmd/cg
    
    # Install
    echo "📦 Installing to $INSTALL_DIR..."
    sudo mv "$BINARY_NAME" "$INSTALL_DIR/"
    
    # Cleanup
    cd /
    rm -rf "$TEMP_DIR"
    
    echo "✅ cgvg installed successfully!"
    echo "🔍 Verifying installation..."
    
    if command -v cg >/dev/null 2>&1; then
        echo "✅ cg is available in PATH"
        cg --help | head -3
    else
        echo "⚠️  cg not found in PATH. You may need to add $INSTALL_DIR to your PATH"
    fi
    
    # Check for ripgrep
    if ! command -v rg >/dev/null 2>&1; then
        echo ""
        echo "⚠️  ripgrep (rg) not found. Install with:"
        echo "   brew install ripgrep"
    fi
    
else
    echo "❌ Go not found. Please install Go first:"
    echo "   brew install go"
    echo "   Or download from: https://golang.org/dl/"
    exit 1
fi
