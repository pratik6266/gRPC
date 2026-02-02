# Restaurant Service (Go)

A gRPC service that handles order validation and restaurant business logic, implemented in Go.

## Overview

The Restaurant service provides gRPC endpoints for checking order feasibility. It implements business rules such as:

- Item availability validation
- Quantity limits per order
- Service capacity checks

## Architecture

- **Protocol**: gRPC
- **Language**: Go
- **Port**: 50051
- **Dependencies**: Utils package for shared proto definitions

## API

### CheckOrder

Validates whether a restaurant can fulfill a given order.

**Request**: `OrderRequest`
```go
type OrderRequest struct {
    OrderId  string
    Item     string
    Quantity int32
}
```

**Response**: `OrderResponse`
```go
type OrderResponse struct {
    Possible bool
    Message  string
}
```

### Business Rules

Current implementation includes:

- **Pizza**: Always available, no quantity limits
- **Burger**: Limited to 5 units per order
- **Other items**: Assumed available (extensible)

## Usage

### Local Development

1. Start the service:
```bash
cd go && go run ./restaurant
```

2. The service will be available at `localhost:50051`

### Docker

The service runs automatically in Docker Compose:

```bash
docker-compose -f go/docker-compose.yml up restaurant-go
```

### Testing the Service

Use grpcurl or similar tools to test gRPC endpoints:

```bash
# Install grpcurl
go install github.com/fullstorydev/grpcurl@latest

# Test CheckOrder
grpcurl -plaintext -d '{"orderId":"123","item":"pizza","quantity":2}' localhost:50051 restaurant.RestaurantService.CheckOrder
```

## Configuration

### Environment Variables

- None currently required (runs on default port)

### Ports

- **50051**: gRPC service port

## Development

### Project Structure

```
go/restaurant/
├── main.go          # Main service implementation
└── README.md        # This file
```

### Adding Business Logic

1. Modify the `CheckOrder` method in `main.go`
2. Add new validation rules
3. Update error messages
4. Test with various scenarios

### Extending the API

1. Add new RPC methods to `order.proto` in utils package
2. Regenerate Go code
3. Implement the methods in `main.go`
4. Update client code in order service
5. Test the integration

## Dependencies

- `grpc-monorepo-go/utils`: Shared utilities and proto definitions
- `google.golang.org/grpc`: gRPC framework for Go

## Building

### Local Build

```bash
make build-restaurant
# or: cd go && go build -o bin/restaurant ./restaurant
```

### Docker Build

```bash
make docker-build
# or: docker-compose -f go/docker-compose.yml build
```

## Testing

### Unit Tests

Add tests in a `*_test.go` file:

```go
func TestCheckOrder(t *testing.T) {
    server := &server{}
    req := &utils.OrderRequest{
        OrderId:  "test",
        Item:     "pizza",
        Quantity: 2,
    }

    resp, err := server.CheckOrder(context.Background(), req)
    if err != nil {
        t.Fatalf("CheckOrder failed: %v", err)
    }

    if !resp.Possible {
        t.Errorf("Expected order to be possible")
    }
}
```

Run tests:

```bash
make test-restaurant
# or: cd go && go test ./restaurant/...
```

### Integration Tests

Test with the Order service to ensure end-to-end functionality.

### Load Testing

Use `ghz` for gRPC load testing:

```bash
go install github.com/bojand/ghz@latest

ghz --insecure \
  --proto go/utils/order.proto \
  --call restaurant.RestaurantService.CheckOrder \
  --data '{"orderId":"test","item":"pizza","quantity":1}' \
  localhost:50051
```

## Deployment

### Docker

Built as part of the Go Dockerfile with health checks.

### Production Considerations

- Add authentication/authorization
- Implement rate limiting
- Add metrics collection (Prometheus)
- Configure logging levels
- Set up monitoring/alerting
- Add graceful shutdown
- Configure TLS

## Monitoring

### Health Checks

The service includes basic health check capabilities for Docker Compose orchestration.

### Logging

- Console logging for development
- Structured logging for production
- Log levels: Debug, Info, Warn, Error

### Metrics

Consider implementing:
- Request count and latency
- Error rates
- gRPC call metrics
- Business logic metrics

## Troubleshooting

### Common Issues

1. **Port already in use**: Change port in code or free up 50051
2. **Proto compilation errors**: Check proto file syntax and regenerate
3. **Connection refused**: Ensure service is running and accessible

### Debug Mode

Run with debug logging:

```bash
cd go && GRPC_GO_LOG_VERBOSITY_LEVEL=99 GRPC_GO_LOG_SEVERITY_LEVEL=info go run ./restaurant
```

### Performance Profiling

```bash
cd go && go tool pprof http://localhost:50051/debug/pprof/profile
```

## Future Enhancements

- Order persistence with database
- Real-time order tracking
- Menu management
- Inventory tracking
- Order queuing and prioritization
- Multi-restaurant support
- Geographic location services