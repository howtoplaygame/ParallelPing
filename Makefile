.PHONY: build build-all clean help

# Default target
all: build

# Build for current platform only
build:
	@echo "Building for current platform..."
	go build -o parallelping main.go
	@echo "Build complete! Executable: ./parallelping"

# Build for all platforms
build-all:
	@echo "Building for all platforms..."
	@mkdir -p build
	@echo "Building for Linux (amd64)..."
	GOOS=linux GOARCH=amd64 go build -o build/parallelping-linux-amd64 main.go
	@echo "Building for Linux (arm64)..."
	GOOS=linux GOARCH=arm64 go build -o build/parallelping-linux-arm64 main.go
	@echo "Building for macOS (amd64)..."
	GOOS=darwin GOARCH=amd64 go build -o build/parallelping-darwin-amd64 main.go
	@echo "Building for macOS (arm64)..."
	GOOS=darwin GOARCH=arm64 go build -o build/parallelping-darwin-arm64 main.go
	@echo "Building for Windows (amd64)..."
	GOOS=windows GOARCH=amd64 go build -o build/parallelping-windows-amd64.exe main.go
	@echo "Building for Windows (arm64)..."
	GOOS=windows GOARCH=arm64 go build -o build/parallelping-windows-arm64.exe main.go
	@echo ""
	@echo "Build complete! Executables are in the build/ directory:"
	@ls -lh build/

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf build/
	rm -f parallelping parallelping-*.exe
	@echo "Clean complete!"

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

# Show help
help:
	@echo "ParallelPing Makefile"
	@echo ""
	@echo "Targets:"
	@echo "  make build      - Build for current platform only"
	@echo "  make build-all  - Build for all platforms (creates build/ directory)"
	@echo "  make clean      - Remove build artifacts"
	@echo "  make deps       - Download and tidy dependencies"
	@echo "  make help       - Show this help message"

