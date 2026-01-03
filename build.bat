@echo off
REM Build script for ParallelPing (Windows)
REM This script builds the program for Windows, Linux, and macOS

echo Building ParallelPing for multiple platforms...

REM Create build directory
if not exist build mkdir build

REM Build for Linux (amd64)
echo Building for Linux (amd64)...
set GOOS=linux
set GOARCH=amd64
go build -o build\parallelping-linux-amd64 main.go

REM Build for Linux (arm64)
echo Building for Linux (arm64)...
set GOOS=linux
set GOARCH=arm64
go build -o build\parallelping-linux-arm64 main.go

REM Build for macOS (amd64)
echo Building for macOS (amd64)...
set GOOS=darwin
set GOARCH=amd64
go build -o build\parallelping-darwin-amd64 main.go

REM Build for macOS (arm64)
echo Building for macOS (arm64)...
set GOOS=darwin
set GOARCH=arm64
go build -o build\parallelping-darwin-arm64 main.go

REM Build for Windows (amd64)
echo Building for Windows (amd64)...
set GOOS=windows
set GOARCH=amd64
go build -o build\parallelping-windows-amd64.exe main.go

REM Build for Windows (arm64)
echo Building for Windows (arm64)...
set GOOS=windows
set GOARCH=arm64
go build -o build\parallelping-windows-arm64.exe main.go

echo.
echo Build complete! Executables are in the build\ directory:
dir build\

