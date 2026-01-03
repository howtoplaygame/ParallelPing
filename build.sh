#!/bin/bash

# Build script for ParallelPing
# This script builds the program for Windows, Linux, and macOS

echo "Building ParallelPing for multiple platforms..."

# Create build directory
mkdir -p build

# Build for Linux (amd64)
echo "Building for Linux (amd64)..."
GOOS=linux GOARCH=amd64 go build -o build/parallelping-linux-amd64 main.go

# Build for Linux (arm64)
echo "Building for Linux (arm64)..."
GOOS=linux GOARCH=arm64 go build -o build/parallelping-linux-arm64 main.go

# Build for macOS (amd64)
echo "Building for macOS (amd64)..."
GOOS=darwin GOARCH=amd64 go build -o build/parallelping-darwin-amd64 main.go

# Build for macOS (arm64)
echo "Building for macOS (arm64)..."
GOOS=darwin GOARCH=arm64 go build -o build/parallelping-darwin-arm64 main.go

# Build for Windows (amd64)
echo "Building for Windows (amd64)..."
GOOS=windows GOARCH=amd64 go build -o build/parallelping-windows-amd64.exe main.go

# Build for Windows (arm64)
echo "Building for Windows (arm64)..."
GOOS=windows GOARCH=arm64 go build -o build/parallelping-windows-arm64.exe main.go

echo ""
echo "Build complete! Executables are in the build/ directory:"
ls -lh build/

