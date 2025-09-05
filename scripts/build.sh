#!/bin/bash
# scripts/build.sh
set -e

echo "Building Go binaries..."

# Create bin directory if it doesn't exist
mkdir -p bin

# Build API Lambda function
echo "Building API Lambda function..."
cd cmd/api
GOOS=linux GOARCH=amd64 go build -o ../../bin/api
if [ $? -ne 0 ]; then
    echo "Failed to build API function"
    exit 1
fi
cd ../..

# Build Image Processor Lambda function
echo "Building Image Processor Lambda function..."
cd cmd/image-processor
GOOS=linux GOARCH=amd64 go build -o ../../bin/image-processor
if [ $? -ne 0 ]; then
    echo "Failed to build image processor function"
    exit 1
fi
cd ../..

echo "Build complete!"