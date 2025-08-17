# gRPC-Kafka Microservice

A complete microservice implementation in Go that combines gRPC for API communication and Kafka for event streaming.

## Features

- **gRPC API**: RESTful-like API using Protocol Buffers
- **Kafka Integration**: Event streaming for user operations
- **Event-Driven Architecture**: Publishes events for all CRUD operations
- **Graceful Shutdown**: Proper cleanup of resources
- **Docker Support**: Easy setup with Docker Compose
- **Configuration**: YAML-based configuration

## Project Structure

```
grpc-kafka-microservice/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go            # Configuration management
│   ├── handlers/
│   │   └── user_handler.go      # gRPC service implementation
│   ├── kafka/
│   │   ├── consumer.go          # Kafka consumer
│   │   └── producer.go          # Kafka producer
│   └── models/
│       └── user.go              # Data models
├── proto/
│   └── user/
│       └── user.proto           # Protocol buffer definitions
├── pkg/
│   └── pb/
│       └── user.pb.go           # Generated protobuf code
├── config.yaml                  # Configuration file
├── docker-compose.yml           # Docker services
├── Makefile                     # Build automation
├── go.mod                       # Go modules
└── README.md                    # This file
```

## Prerequisites

- Go 1.21 or higher
- Docker and Docker Compose
- Protocol Buffer compiler (protoc)
- grpcurl (for testing)

### Install Protocol Buffer Compiler

**macOS:**
```bash
brew install protobuf
```

**Ubuntu/Debian:**
```bash
sudo apt update
sudo apt install -y protobuf-compiler
```

**Windows:**
Download from [Protocol Buffers releases](https://github.com/protocolbuffers/protobuf/releases)

### Install Go plugins for protoc

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

### Install grpcurl (for testing)

```bash
# macOS
brew install grpcurl

# Go install
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest
```

## Quick Start

1. **Clone the repository:**
```bash
git clone <repository-url>
cd grpc-kafka-microservice
```

2. **Install dependencies:**
```bash
make deps
```

3. **Start Kafka and Zookeeper:**
```bash
make docker-up
```

4. **Generate protobuf code:**
```bash
make proto
```

5. **Build and run the service:**
```bash
make run
```

The service will start on `localhost:50051`

## Usage

### API Endpoints

The service provides the following gRPC methods:

- `CreateUser(CreateUserRequest) returns (CreateUserResponse)`
- `GetUser(GetUserRequest) returns (GetUserResponse)`
- `ListUsers(ListUsersRequest) returns (ListUsersResponse)`
- `UpdateUser(UpdateUserRequest) returns (UpdateUserResponse)`
- `DeleteUser(DeleteUserRequest) returns (DeleteUserResponse)`

### Testing with grpcurl

**Create a user:**
```bash
grpcurl -plaintext -d '{"name":"John Doe","email":"john@example.com"}' \
  localhost:50051 user.UserService/CreateUser
```

**Get a user:**
```bash
grpcurl -plaintext -d '{"id":"<user-id>"}' \
  localhost:50051 user.UserService/GetUser
```

**List users:**
```bash
grpcurl -plaintext -d '{"page":1,"limit":10}' \
  localhost:50051 user.UserService/ListUsers
```

**Update a user:**
```bash
grpcurl -plaintext -d '{"id":"<user-id>","name":"Jane Doe","email":"jane@example.com"}' \
  localhost:50051 user.UserService/UpdateUser
```

**Delete a user:**
```bash
grpcurl -plaintext -d '{"id":"<user-id>"}' \
  localhost:50051 user.UserService/DeleteUser
```

### Kafka Events

The service publishes events to Kafka for all user operations:

- `user.created` - When a user is created
- `user.updated` - When a user is updated
- `user.deleted` - When a user is deleted

Event format:
```json
{
  "type": "user.created",
  "user": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "name": "John Doe",
    "email": "john@example.com",
    "created_at": "2023-01-01T00:00:00Z",
    "updated_at": "2023-01-01T00:00:00Z"
  },
  "timestamp": "2023-01-01T00:00:00Z"
}
```

## Configuration

The service uses a YAML configuration file (`config.yaml`):

```yaml
server:
  host: "localhost"
  port: "50051"

kafka:
  brokers:
    - "localhost:9092"
  topics:
    user_events: "user-events"
  consumer:
    group_id: "user-service-group"
```

## Development

### Available Make Commands

- `make proto` - Generate protobuf code
- `make build` - Build the application
- `make run` - Build and run the application
- `make clean` - Clean build artifacts
- `make docker-up` - Start Docker services
- `make docker-down` - Stop Docker services
- `make test` - Run tests
- `make fmt` - Format code
- `make lint` - Lint code
- `make create-topic` - Create Kafka topic
- `make list-topics` - List Kafka topics
- `make test-grpc` - Test gRPC endpoints

### Monitoring

Access Kafka UI at http://localhost:8080 to monitor Kafka topics and messages.

## Architecture

### Event Flow

1. Client sends gRPC request
2. Handler processes the request
3. Data is stored (in-memory for demo)
4. Event is published to Kafka
5. Consumer receives and processes the event
6. Response is sent back to client

### Components

- **gRPC Server**: Handles API requests
- **Kafka Producer**: Publishes events
- **Kafka Consumer**: Processes events
- **Event Handlers**: Business logic for event processing

## Production Considerations

- Replace in-memory storage with a proper database
- Implement proper error handling and retries
- Add authentication and authorization
- Implement health checks
- Add monitoring and observability
- Use proper logging
- Implement circuit breakers
- Add rate limiting
- Use environment variables for configuration

## Testing

Run the test suite:
```bash
make test
```

Test individual components:
```bash
go test ./internal/handlers/
go test ./internal/kafka/
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Commit your changes
4. Push to the branch
5. Create a Pull Request

## License

This project is licensed under the MIT License.