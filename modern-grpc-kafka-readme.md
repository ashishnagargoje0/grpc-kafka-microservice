# gRPC-Kafka Microservice

[![Go Version](https://img.shields.io/badge/Go-1.23+-00ADD8?style=flat&logo=go)](https://golang.org/)
[![gRPC](https://img.shields.io/badge/gRPC-1.65+-4285F4?style=flat&logo=grpc)](https://grpc.io/)
[![Kafka](https://img.shields.io/badge/Kafka-3.6+-231F20?style=flat&logo=apache-kafka)](https://kafka.apache.org/)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?style=flat&logo=docker)](https://docker.com/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

A modern, production-ready microservice implementation in Go that combines gRPC for high-performance API communication and Apache Kafka for reliable event streaming. Built with contemporary patterns including observability, security, and cloud-native deployment support.

## 🚀 Features

### Core Functionality
- **High-Performance gRPC API** - Protocol Buffers with HTTP/JSON gateway support
- **Event-Driven Architecture** - Kafka integration for reliable event streaming
- **CRUD Operations** - Complete user management with event publishing
- **Database Integration** - PostgreSQL support with connection pooling
- **Graceful Shutdown** - Proper resource cleanup and signal handling

### Modern Stack
- **Observability** - OpenTelemetry tracing and Prometheus metrics
- **Security** - TLS, JWT authentication, and rate limiting
- **Validation** - Protocol buffer field validation
- **Health Checks** - gRPC health checking protocol
- **Configuration** - Environment-based config with YAML defaults
- **Docker Support** - Multi-stage builds and compose setup

### Development Experience
- **Hot Reload** - Air for development auto-reload
- **Testing** - Comprehensive test suite with testcontainers
- **Linting** - golangci-lint integration
- **Documentation** - Auto-generated API docs

## 📁 Project Structure

```
grpc-kafka-microservice/
├── cmd/
│   └── server/
│       └── main.go                 # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go              # Configuration management
│   ├── handlers/
│   │   ├── user_handler.go        # gRPC service implementation
│   │   └── health_handler.go      # Health check implementation
│   ├── middleware/
│   │   ├── auth.go               # Authentication middleware
│   │   ├── logging.go            # Structured logging
│   │   ├── recovery.go           # Panic recovery
│   │   └── validation.go         # Request validation
│   ├── kafka/
│   │   ├── consumer.go           # Kafka consumer with retries
│   │   └── producer.go           # Kafka producer with batching
│   ├── database/
│   │   ├── migrations/           # Database migrations
│   │   ├── postgres.go          # PostgreSQL implementation
│   │   └── repository.go        # Data access layer
│   ├── observability/
│   │   ├── tracing.go           # OpenTelemetry setup
│   │   └── metrics.go           # Prometheus metrics
│   └── models/
│       ├── user.go              # Data models
│       └── events.go            # Event models
├── proto/
│   └── user/
│       └── v1/
│           └── user.proto        # Versioned Protocol Buffers
├── pkg/
│   ├── pb/
│   │   └── user/
│   │       └── v1/              # Generated protobuf code
│   └── testutil/
│       └── containers.go        # Test containers setup
├── deployments/
│   ├── docker/
│   │   └── Dockerfile           # Multi-stage Docker build
│   ├── k8s/                     # Kubernetes manifests
│   └── terraform/               # Infrastructure as code
├── scripts/
│   ├── generate.sh              # Code generation
│   ├── migrate.sh               # Database migrations
│   └── test.sh                  # Test runner
├── .air.toml                    # Hot reload configuration
├── .golangci.yml               # Linter configuration
├── config.yaml                 # Default configuration
├── docker-compose.yml          # Local development setup
├── Makefile                    # Build automation
├── go.mod                      # Go modules
└── README.md                   # This file
```

## 🏁 Quick Start

### Prerequisites

- **Go 1.23+** - [Download](https://golang.org/dl/)
- **Docker & Docker Compose** - [Install Docker](https://docs.docker.com/get-docker/)
- **Protocol Buffer Compiler** - [Install Guide](https://grpc.io/docs/protoc-installation/)

### Installation

1. **Clone and setup:**
```bash
git clone <repository-url>
cd grpc-kafka-microservice
make setup
```

2. **Start infrastructure:**
```bash
make docker-up
```

3. **Run database migrations:**
```bash
make migrate-up
```

4. **Start the service:**
```bash
make run
# or for development with hot reload:
make dev
```

The service will be available at:
- **gRPC**: `localhost:50051`
- **HTTP Gateway**: `localhost:8080`
- **Health Check**: `localhost:8080/health`
- **Metrics**: `localhost:9090/metrics`

## 🔧 Configuration

### Environment Variables

```bash
# Server Configuration
SERVER_HOST=0.0.0.0
SERVER_PORT=50051
HTTP_PORT=8080

# Database
DATABASE_URL=postgres://user:pass@localhost:5432/dbname?sslmode=disable
DATABASE_MAX_OPEN_CONNS=25
DATABASE_MAX_IDLE_CONNS=5

# Kafka
KAFKA_BROKERS=localhost:9092
KAFKA_TOPIC_USER_EVENTS=user-events
KAFKA_CONSUMER_GROUP=user-service-group

# Observability
OTEL_EXPORTER_JAEGER_ENDPOINT=http://localhost:14268/api/traces
OTEL_SERVICE_NAME=grpc-kafka-service
METRICS_ENABLED=true

# Security
JWT_SECRET=your-secret-key
TLS_ENABLED=false
RATE_LIMIT_RPS=100
```

### Configuration File (config.yaml)

```yaml
server:
  host: "0.0.0.0"
  port: "50051"
  http_port: "8080"
  reflection: true
  health_check: true

database:
  driver: "postgres"
  dsn: "${DATABASE_URL}"
  max_open_conns: 25
  max_idle_conns: 5
  conn_max_lifetime: "5m"

kafka:
  brokers:
    - "localhost:9092"
  topics:
    user_events: "user-events"
  consumer:
    group_id: "user-service-group"
    auto_offset_reset: "earliest"
  producer:
    timeout: "10s"
    retry_max: 3

observability:
  tracing:
    enabled: true
    endpoint: "http://localhost:14268/api/traces"
    service_name: "grpc-kafka-service"
  metrics:
    enabled: true
    port: "9090"

security:
  tls:
    enabled: false
  auth:
    enabled: false
    jwt_secret: ""
  rate_limiting:
    enabled: true
    rps: 100
```

## 📡 API Usage

### gRPC Endpoints

The service provides the following gRPC methods with HTTP gateway support:

| Method | gRPC | HTTP | Description |
|--------|------|------|-------------|
| CreateUser | `user.v1.UserService/CreateUser` | `POST /v1/users` | Create a new user |
| GetUser | `user.v1.UserService/GetUser` | `GET /v1/users/{id}` | Get user by ID |
| ListUsers | `user.v1.UserService/ListUsers` | `GET /v1/users` | List users with pagination |
| UpdateUser | `user.v1.UserService/UpdateUser` | `PATCH /v1/users/{id}` | Update user with field mask |
| DeleteUser | `user.v1.UserService/DeleteUser` | `DELETE /v1/users/{id}` | Delete user |

### Examples

#### Using gRPC (grpcurl)

```bash
# Create a user
grpcurl -plaintext -d '{
  "name": "John Doe",
  "email": "john@example.com"
}' localhost:50051 user.v1.UserService/CreateUser

# Get a user
grpcurl -plaintext -d '{
  "id": "550e8400-e29b-41d4-a716-446655440000"
}' localhost:50051 user.v1.UserService/GetUser

# List users
grpcurl -plaintext -d '{
  "page": 1,
  "limit": 10
}' localhost:50051 user.v1.UserService/ListUsers

# Update user (partial update with field mask)
grpcurl -plaintext -d '{
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "Jane Doe"
  },
  "update_mask": {"paths": ["name"]}
}' localhost:50051 user.v1.UserService/UpdateUser

# Delete a user
grpcurl -plaintext -d '{
  "id": "550e8400-e29b-41d4-a716-446655440000"
}' localhost:50051 user.v1.UserService/DeleteUser
```

#### Using HTTP/JSON

```bash
# Create a user
curl -X POST http://localhost:8080/v1/users \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"john@example.com"}'

# Get a user
curl http://localhost:8080/v1/users/550e8400-e29b-41d4-a716-446655440000

# List users
curl "http://localhost:8080/v1/users?page=1&limit=10"

# Update user
curl -X PATCH http://localhost:8080/v1/users/550e8400-e29b-41d4-a716-446655440000 \
  -H "Content-Type: application/json" \
  -d '{"name":"Jane Doe","updateMask":{"paths":["name"]}}'

# Delete user
curl -X DELETE http://localhost:8080/v1/users/550e8400-e29b-41d4-a716-446655440000
```

## 📊 Events & Kafka

### Event Types

The service publishes events to Kafka for all user operations:

| Event Type | Description | Trigger |
|-----------|-------------|---------|
| `user.created` | User creation | CreateUser API call |
| `user.updated` | User modification | UpdateUser API call |
| `user.deleted` | User deletion | DeleteUser API call |

### Event Schema

```json
{
  "type": "user.created",
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "John Doe",
    "email": "john@example.com",
    "createdAt": "2025-01-01T00:00:00Z",
    "updatedAt": "2025-01-01T00:00:00Z",
    "metadata": {}
  },
  "timestamp": "2025-01-01T00:00:00Z",
  "source": "grpc-kafka-service",
  "version": "1.0"
}
```

### Consuming Events

```bash
# Listen to user events
kafka-console-consumer --bootstrap-server localhost:9092 \
  --topic user-events --from-beginning
```

## 🔧 Development

### Available Make Commands

| Command | Description |
|---------|-------------|
| `make setup` | Install dependencies and tools |
| `make proto` | Generate protobuf code |
| `make build` | Build the application |
| `make run` | Build and run the application |
| `make dev` | Run with hot reload (Air) |
| `make test` | Run test suite |
| `make test-coverage` | Run tests with coverage |
| `make lint` | Run linter |
| `make fmt` | Format code |
| `make docker-up` | Start Docker services |
| `make docker-down` | Stop Docker services |
| `make migrate-up` | Run database migrations |
| `make migrate-down` | Rollback migrations |
| `make docs` | Generate API documentation |

### Testing

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# Run integration tests
make test-integration

# Run specific package tests
go test ./internal/handlers/... -v

# Run tests with race detector
go test -race ./...
```

### Code Generation

```bash
# Generate protobuf code
make proto

# Generate mocks
make generate-mocks

# Generate all code
make generate
```

## 📈 Monitoring & Observability

### Metrics

Prometheus metrics available at `http://localhost:9090/metrics`:

- `grpc_requests_total` - Total gRPC requests
- `grpc_request_duration_seconds` - Request duration histogram
- `kafka_messages_produced_total` - Kafka messages produced
- `kafka_messages_consumed_total` - Kafka messages consumed
- `database_connections_open` - Open database connections

### Tracing

OpenTelemetry traces exported to Jaeger:
- **Jaeger UI**: `http://localhost:16686`
- Automatic gRPC and Kafka instrumentation
- Custom spans for business logic

### Health Checks

```bash
# gRPC health check
grpcurl -plaintext localhost:50051 grpc.health.v1.Health/Check

# HTTP health check
curl http://localhost:8080/health
```

### Logs

Structured JSON logging with contextual information:

```json
{
  "level": "info",
  "time": "2025-01-01T00:00:00Z",
  "msg": "grpc request completed",
  "method": "/user.v1.UserService/CreateUser",
  "duration": "15.2ms",
  "status": "OK",
  "trace_id": "4bf92f3577b34da6a3ce929d0e0e4736"
}
```

## 🚀 Deployment

### Docker

```bash
# Build image
docker build -t grpc-kafka-service .

# Run container
docker run -p 50051:50051 -p 8080:8080 grpc-kafka-service
```

### Kubernetes

```bash
# Deploy to Kubernetes
kubectl apply -f deployments/k8s/

# Check deployment
kubectl get pods -l app=grpc-kafka-service
```

### Docker Compose (Development)

```bash
# Start all services
docker-compose up -d

# View logs
docker-compose logs -f grpc-kafka-service
```

## 🔒 Security Considerations

- **TLS/SSL**: Enable TLS for production deployments
- **Authentication**: JWT-based authentication support
- **Authorization**: Role-based access control ready
- **Rate Limiting**: Configurable rate limiting per client
- **Input Validation**: Protocol buffer field validation
- **SQL Injection**: Prepared statements and parameterized queries
- **Secrets Management**: Environment-based secret handling

## 🏗️ Architecture

### Event Flow

```
Client Request → gRPC Handler → Business Logic → Database
                     ↓
               Kafka Producer → Event Stream → Consumers
                     ↓
              Response to Client
```

### Components

- **gRPC Server**: High-performance API gateway
- **HTTP Gateway**: RESTful API compatibility
- **Kafka Producer**: Reliable event publishing
- **Kafka Consumer**: Event stream processing
- **PostgreSQL**: Persistent data storage
- **OpenTelemetry**: Distributed tracing
- **Prometheus**: Metrics collection

## 📝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Run tests (`make test`)
4. Commit changes (`git commit -m 'Add amazing feature'`)
5. Push to branch (`git push origin feature/amazing-feature`)
6. Open a Pull Request

### Development Guidelines

- Follow [Effective Go](https://golang.org/doc/effective_go.html) guidelines
- Write tests for new functionality
- Update documentation for API changes
- Use conventional commit messages
- Ensure code coverage > 80%

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🤝 Support

- **Documentation**: [Wiki](../../wiki)
- **Issues**: [GitHub Issues](../../issues)
- **Discussions**: [GitHub Discussions](../../discussions)

---

**Built with ❤️ using Go, gRPC, and Apache Kafka**