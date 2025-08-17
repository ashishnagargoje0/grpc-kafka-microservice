.PHONY: proto build run clean docker-up docker-down test

# Variables
PROTO_DIR=proto
PB_DIR=pkg/pb
BINARY_NAME=grpc-kafka-server

# Generate protobuf code
proto:
	@echo "Generating protobuf code..."
	protoc --proto_path=$(PROTO_DIR) \
		--go_out=$(PB_DIR) \
		--go_opt=paths=source_relative \
		--go-grpc_out=$(PB_DIR) \
		--go-grpc_opt=paths=source_relative \
		$(PROTO_DIR)/user/user.proto

# Build the application
build: proto
	@echo "Building application..."
	go build -o bin/$(BINARY_NAME) cmd/server/main.go

# Run the application
run: build
	@echo "Running application..."
	./bin/$(BINARY_NAME)

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -rf bin/
	rm -rf $(PB_DIR)/*.pb.go

# Start Docker services (Kafka, Zookeeper)
docker-up:
	@echo "Starting Docker services..."
	@if command -v docker-compose >/dev/null 2>&1; then \
		docker-compose up -d; \
	elif command -v docker >/dev/null 2>&1 && docker compose version >/dev/null 2>&1; then \
		docker compose up -d; \
	else \
		echo "Neither 'docker-compose' nor 'docker compose' found. Please install Docker Compose."; \
		exit 1; \
	fi

# Stop Docker services
docker-down:
	@echo "Stopping Docker services..."
	@if command -v docker-compose >/dev/null 2>&1; then \
		docker-compose down; \
	elif command -v docker >/dev/null 2>&1 && docker compose version >/dev/null 2>&1; then \
		docker compose down; \
	else \
		echo "Neither 'docker-compose' nor 'docker compose' found. Please install Docker Compose."; \
		exit 1; \
	fi

# Run tests
test:
	@echo "Running tests..."
	go test ./...

# Install dependencies
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Lint code
lint:
	@echo "Linting code..."
	golangci-lint run

# Create Kafka topic
create-topic:
	@echo "Creating Kafka topic..."
	docker exec -it kafka kafka-topics --create \
		--topic user-events \
		--bootstrap-server localhost:9092 \
		--partitions 3 \
		--replication-factor 1

# List Kafka topics
list-topics:
	@echo "Listing Kafka topics..."
	docker exec -it kafka kafka-topics --list --bootstrap-server localhost:9092

# Test gRPC endpoints
test-grpc:
	@echo "Testing gRPC endpoints..."
	@echo "Creating user..."
	grpcurl -plaintext -d '{"name":"John Doe","email":"john@example.com"}' \
		localhost:50051 user.UserService/CreateUser
	
	@echo "Listing users..."
	grpcurl -plaintext -d '{"page":1,"limit":10}' \
		localhost:50051 user.UserService/ListUsers