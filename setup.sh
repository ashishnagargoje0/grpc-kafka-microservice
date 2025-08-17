#!/bin/bash

set -e

echo "🚀 Setting up gRPC-Kafka Microservice..."

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if Go is installed
if ! command -v go &> /dev/null; then
    print_error "Go is not installed. Please install Go first."
    exit 1
fi

print_status "Go version: $(go version)"

# Install Protocol Buffer compiler
print_status "Installing Protocol Buffer compiler..."
if command -v protoc &> /dev/null; then
    print_status "protoc already installed: $(protoc --version)"
else
    sudo apt update
    sudo apt install -y protobuf-compiler
    print_status "protoc installed: $(protoc --version)"
fi

# Install Go protobuf plugins
print_status "Installing Go protobuf plugins..."
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Install grpcurl
print_status "Installing grpcurl..."
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest

# Add Go bin to PATH if not already there
GOPATH=$(go env GOPATH)
GOBIN="$GOPATH/bin"

if [[ ":$PATH:" != *":$GOBIN:"* ]]; then
    print_status "Adding Go bin to PATH..."
    export PATH=$PATH:$GOBIN
    echo 'export PATH=$PATH:$(go env GOPATH)/bin' >> ~/.bashrc
    print_status "Added $GOBIN to PATH. Please run 'source ~/.bashrc' or restart your terminal."
fi

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    print_error "Docker is not installed. Please install Docker first."
    print_status "You can install Docker using: sudo apt install docker.io"
    exit 1
fi

# Check if Docker Compose is available
if command -v docker-compose &> /dev/null; then
    print_status "docker-compose found: $(docker-compose --version)"
elif docker compose version &> /dev/null 2>&1; then
    print_status "docker compose plugin found: $(docker compose version)"
else
    print_status "Installing Docker Compose..."
    sudo apt install -y docker-compose-plugin
fi

# Create necessary directories
print_status "Creating project directories..."
mkdir -p pkg/pb

# Install Go dependencies
print_status "Installing Go dependencies..."
go mod tidy

# Verify installations
print_status "Verifying installations..."

if command -v protoc &> /dev/null; then
    print_status "✅ protoc: $(protoc --version)"
else
    print_error "❌ protoc not found"
fi

if command -v protoc-gen-go &> /dev/null; then
    print_status "✅ protoc-gen-go: found"
else
    print_error "❌ protoc-gen-go not found"
fi

if command -v protoc-gen-go-grpc &> /dev/null; then
    print_status "✅ protoc-gen-go-grpc: found"
else
    print_error "❌ protoc-gen-go-grpc not found"
fi

if command -v grpcurl &> /dev/null; then
    print_status "✅ grpcurl: found"
else
    print_error "❌ grpcurl not found"
fi

if command -v docker &> /dev/null; then
    print_status "✅ docker: $(docker --version)"
else
    print_error "❌ docker not found"
fi

print_status "🎉 Setup completed!"
print_status ""
print_status "Next steps:"
print_status "1. Run 'source ~/.bashrc' to update your PATH"
print_status "2. Run 'make docker-up' to start Kafka services"
print_status "3. Run 'make proto' to generate protobuf code"
print_status "4. Run 'make run' to start the service"
print_status ""
print_warning "If you get permission errors with Docker, you may need to:"
print_warning "1. Add your user to docker group: sudo usermod -aG docker $USER"
print_warning "2. Log out and log back in"
