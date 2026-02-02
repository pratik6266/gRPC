# gRPC Order Management System (Go)

A microservices-based order management system using gRPC for inter-service communication and REST API for external clients, implemented in Go.

## 🏗️ Architecture

```
User → REST API → gRPC → Restaurant Service
       ↓              ↑
   Order Service   Response
```

- **Order Service**: REST API gateway that accepts user orders
- **Restaurant Service**: gRPC service that validates order feasibility
- **Utils Package**: Shared utilities and protocol buffer definitions

## 📁 Project Structure

```
grpc-monorepo/
├── go/
│   ├── order/           # REST API service
│   │   ├── main.go
│   │   └── README.md
│   ├── restaurant/      # gRPC service
│   │   ├── main.go
│   │   └── README.md
│   ├── utils/           # Shared utilities
│   │   ├── order.proto
│   │   ├── order.pb.go
│   │   ├── order_grpc.pb.go
│   │   └── README.md
│   ├── docker-compose.yml   # Docker orchestration
│   ├── Dockerfile          # Container definition
│   ├── Makefile           # Build automation
│   ├── go.mod             # Go module
│   └── go.sum             # Dependency checksums
└── README.md              # This file
```

## 🚀 Quick Start

### Prerequisites

- Go 1.21+
- Docker & Docker Compose (for containerized deployment)

### Local Development

1. **Install dependencies:**
   ```bash
   cd go && go mod download
   ```

2. **Start Restaurant service (in terminal 1):**
   ```bash
   make run-restaurant
   # or: cd go && go run ./restaurant
   ```

3. **Start Order service (in terminal 2):**
   ```bash
   make run-order
   # or: cd go && go run ./order
   ```

4. **Test the API:**
   ```bash
   curl -X POST http://localhost:3000/order \
     -H "Content-Type: application/json" \
     -d '{"orderId": "123", "item": "pizza", "quantity": 2}'
   ```

### Docker Deployment

```bash
# Build and run
make docker-run
# or: docker-compose -f go/docker-compose.yml up --build

# Run in background
make docker-run-detached
# or: docker-compose -f go/docker-compose.yml up -d --build

# Stop services
make docker-stop
# or: docker-compose -f go/docker-compose.yml down
```

## 📖 API Documentation

### REST API (Order Service)

**Endpoint:** `POST /order`

**Request:**
```json
{
  "orderId": "string",
  "item": "string",
  "quantity": "number"
}
```

**Response:**
```json
{
  "orderId": "string",
  "item": "string",
  "quantity": "number",
  "possible": "boolean",
  "message": "string"
}
```

**Examples:**
```bash
# Valid order
curl -X POST http://localhost:3000/order \
  -H "Content-Type: application/json" \
  -d '{"orderId": "123", "item": "pizza", "quantity": 2}'

# Response: {"orderId":"123","item":"pizza","quantity":2,"possible":true,"message":"Order can be served."}

# Invalid order (too many burgers)
curl -X POST http://localhost:3000/order \
  -H "Content-Type: application/json" \
  -d '{"orderId": "124", "item": "burger", "quantity": 6}'

# Response: {"orderId":"124","item":"burger","quantity":6,"possible":false,"message":"Sorry, we cannot serve more than 5 burgers."}
```

### gRPC API (Restaurant Service)

See `go/utils/order.proto` for service definitions.

## 🛠️ Development

### Available Commands

```bash
# Show all available commands
make help

# Development
make deps              # Download dependencies
make run-restaurant    # Start restaurant service
make run-order         # Start order service

# Building
make build             # Build all services
make build-restaurant  # Build restaurant service
make build-order       # Build order service

# Testing
make test              # Run all tests
make test-order        # Test order service
make test-restaurant   # Test restaurant service

# Code Quality
make fmt               # Format Go code
make vet               # Run go vet
make lint              # Run golangci-lint

# Docker
make docker-build      # Build images
make docker-run        # Run services
make docker-stop       # Stop services
make docker-logs       # Show logs

# Cleanup
make clean             # Clean build artifacts
make health-check      # Check service health
```

### Adding Dependencies

```bash
cd go && go get <package-name>
cd go && go mod tidy
```

### Code Style

- Follow Go conventions and idioms
- Use `gofmt` for formatting
- Use `go vet` for static analysis
- Add GoDoc comments for exported functions
- Write comprehensive tests

## 📚 Service Documentation

Detailed documentation for each service:

- **[Order Service](go/order/README.md)**: REST API implementation and gRPC client
- **[Restaurant Service](go/restaurant/README.md)**: gRPC server and business logic
- **[Utils Package](go/utils/README.md)**: Shared utilities and proto definitions

## 🧪 Testing

### Running Tests

```bash
# All tests
make test

# Individual services
make test-order
make test-restaurant
```

### Test Coverage

Add tests for:
- API endpoints and handlers
- gRPC service methods
- Error handling and edge cases
- Integration scenarios

### Writing Tests

```go
func TestCheckOrder(t *testing.T) {
    // Arrange
    server := &server{}

    // Act
    resp, err := server.CheckOrder(context.Background(), req)

    // Assert
    if err != nil {
        t.Fatalf("Expected no error, got %v", err)
    }
    if !resp.Possible {
        t.Errorf("Expected order to be possible")
    }
}
```

## 🚢 Deployment

### Docker Compose

The `go/docker-compose.yml` provides:

- Multi-stage Docker builds for optimized images
- Service isolation with health checks
- Proper startup order with dependencies
- Network configuration for inter-service communication
- Port mapping for external access

### Production Considerations

- Configure environment variables
- Set up logging aggregation (ELK stack)
- Configure monitoring (Prometheus + Grafana)
- Set up health checks and alerting
- Configure reverse proxy (nginx, Traefik)
- Set up SSL/TLS certificates
- Configure firewall rules
- Set up backup strategies
- Implement graceful shutdown
- Configure resource limits

## 🔍 Monitoring & Observability

### Health Checks

- Docker health checks for service availability
- Application health endpoints (future enhancement)

### Logging

- Structured logging with context
- Configurable log levels
- Request/response logging
- Error tracking with stack traces

### Metrics

Consider implementing:
- HTTP/gRPC request metrics
- Error rates and latency histograms
- Business logic metrics
- Resource usage monitoring

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Make changes with tests
4. Run `make fmt`, `make vet`, and `make test`
5. Commit your changes (`git commit -m 'Add amazing feature'`)
6. Push to the branch (`git push origin feature/amazing-feature`)
7. Open a Pull Request

### Development Workflow

1. **Setup**: `make deps`
2. **Develop**: Make changes to services
3. **Test**: `make test`
4. **Format**: `make fmt`
5. **Build**: `make build`
6. **Deploy**: `make docker-run`

## 📋 Roadmap

- [ ] Add comprehensive test suite
- [ ] Implement authentication/authorization
- [ ] Add order persistence with database
- [ ] Implement real-time order tracking
- [ ] Set up CI/CD pipeline (GitHub Actions)
- [ ] Add API documentation (Swagger/OpenAPI)
- [ ] Implement rate limiting and circuit breakers
- [ ] Add comprehensive monitoring and alerting
- [ ] Set up automated testing and deployment
- [ ] Add database integration (PostgreSQL)
- [ ] Implement order queuing and processing
- [ ] Add distributed tracing (Jaeger)
- [ ] Implement service mesh (Istio)
- [ ] Add configuration management
- [ ] Implement feature flags

## 📄 License

MIT License - see LICENSE file for details.

## 🆘 Troubleshooting

### Common Issues

1. **Services won't start**: Check port availability (3000, 50051)
2. **gRPC connection failed**: Ensure Restaurant service is running first
3. **Docker build fails**: Clear Docker cache and check Go version
4. **Go module issues**: Run `go mod tidy` and check go.mod

### Getting Help

1. Check service-specific READMEs
2. Review Docker logs: `make docker-logs`
3. Check health: `make health-check`
4. Enable debug logging with environment variables

### Debug Mode

```bash
# Enable gRPC debugging
GRPC_GO_LOG_VERBOSITY_LEVEL=99 GRPC_GO_LOG_SEVERITY_LEVEL=info make run-restaurant

# Enable all debugging
GRPC_DEBUG=all make run-order
```

### Performance Analysis

```bash
# CPU profiling
go tool pprof http://localhost:3000/debug/pprof/profile

# Memory profiling
go tool pprof http://localhost:3000/debug/pprof/heap
```

## 🔗 Related Projects

- [Node.js Implementation](../node/README.md): Same system implemented in Node.js
- [Protocol Buffers](https://developers.google.com/protocol-buffers): Data serialization format
- [gRPC](https://grpc.io/): High-performance RPC framework