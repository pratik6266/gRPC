# Order Service (Go)

A REST API service that handles order requests and communicates with the Restaurant service via gRPC, implemented in Go.

## Overview

The Order service provides a RESTful API for users to place orders. It acts as the entry point for the system, validating requests and coordinating with the Restaurant service to check order feasibility.

## Architecture

- **API**: REST (net/http)
- **Language**: Go
- **Port**: 3000 (3001 in Docker)
- **Communication**: gRPC client to Restaurant service
- **Dependencies**: Utils package for shared proto definitions

## API Endpoints

### POST /order

Place a new order and check its feasibility with the restaurant.

**Request Body**:
```json
{
  "orderId": "string",
  "item": "string",
  "quantity": "number"
}
```

**Response**:
```json
{
  "orderId": "string",
  "item": "string",
  "quantity": "number",
  "possible": "boolean",
  "message": "string"
}
```

**Status Codes**:
- `200`: Order processed successfully
- `400`: Invalid request data
- `500`: Internal server error or gRPC communication failure

## Usage

### Local Development

1. Ensure Restaurant service is running on port 50051
2. Start the Order service:
```bash
cd go && go run ./order
```

3. API will be available at `http://localhost:3000`

### Docker

Runs automatically in Docker Compose:

```bash
docker-compose -f go/docker-compose.yml up order-go
```

### Testing the API

```bash
# Place an order
curl -X POST http://localhost:3000/order \
  -H "Content-Type: application/json" \
  -d '{"orderId": "123", "item": "pizza", "quantity": 2}'

# Response
{
  "orderId": "123",
  "item": "pizza",
  "quantity": 2,
  "possible": true,
  "message": "Order can be served."
}
```

## Configuration

### Environment Variables

- `RESTAURANT_HOST`: Restaurant service hostname (default: `localhost`)
- `RESTAURANT_PORT`: Restaurant service port (default: `50051`)

### Ports

- **3000**: REST API port (local development)
- **3001**: REST API port (Docker, mapped to 3000 internally)

## Development

### Project Structure

```
go/order/
├── main.go          # Main API server and gRPC client
└── README.md        # This file
```

### Adding API Endpoints

1. Define new HTTP handlers in `main.go`
2. Add request validation
3. Implement business logic
4. Add error handling
5. Update this README

### Modifying gRPC Communication

1. Update proto definitions in utils package
2. Regenerate Go code
3. Modify client creation and calls in `main.go`
4. Handle new response types
5. Test integration

## Dependencies

- `grpc-monorepo-go/utils`: Shared utilities and proto definitions
- `google.golang.org/grpc`: gRPC client implementation

## Building

### Local Build

```bash
make build-order
# or: cd go && go build -o bin/order ./order
```

### Docker Build

```bash
make docker-build
# or: docker-compose -f go/docker-compose.yml build
```

## Testing

### API Testing

```bash
# Using curl
curl -X POST http://localhost:3000/order \
  -H "Content-Type: application/json" \
  -d '{"orderId":"test","item":"pizza","quantity":1}'

# Using httpie
http POST http://localhost:3000/order \
  orderId="test" item="pizza" quantity:=1
```

### Unit Tests

Add tests in a `*_test.go` file:

```go
func TestCheckOrderHandler(t *testing.T) {
    // Create test server
    // Send request
    // Assert response
}

func TestGRPCClient(t *testing.T) {
    // Mock gRPC server
    // Test client calls
    // Assert responses
}
```

Run tests:

```bash
make test-order
# or: cd go && go test ./order/...
```

### Integration Tests

Test end-to-end scenarios with both services running.

### Load Testing

Use tools like Artillery for API load testing:

```yaml
# artillery.yml
config:
  target: 'http://localhost:3000'
  phases:
    - duration: 60
      arrivalRate: 10

scenarios:
  - name: 'Place order'
    requests:
      - method: 'POST'
        url: '/order'
        json:
          orderId: 'test-{{ $randomInt }}'
          item: 'pizza'
          quantity: 1
```

## Deployment

### Docker

Built as part of the Go Dockerfile with proper service dependencies.

### Production Considerations

- Add API authentication/authorization (JWT, OAuth)
- Implement rate limiting
- Add request/response logging
- Set up API documentation (Swagger/OpenAPI)
- Configure CORS if needed
- Add health check endpoints (`GET /health`)
- Implement graceful shutdown
- Configure TLS/HTTPS
- Add request ID tracing
- Set up distributed tracing (Jaeger, Zipkin)

## Monitoring

### Health Checks

Add endpoints like `GET /health` for monitoring:

```go
func healthHandler(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    w.Write([]byte("OK"))
}
```

### Logging

- Structured JSON logging for production
- Request logging middleware
- Error logging with context
- Log levels: Debug, Info, Warn, Error

### Metrics

Consider implementing:
- HTTP request metrics (Prometheus)
- gRPC client metrics
- Error rates and latency
- Business metrics

## Middleware

### Request Parsing

- JSON request body parsing
- Request validation
- Error handling

### CORS

Add CORS middleware for web clients:

```go
func corsMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

        if r.Method == "OPTIONS" {
            w.WriteHeader(http.StatusOK)
            return
        }

        next.ServeHTTP(w, r)
    })
}
```

## Error Handling

### API Errors

- **400 Bad Request**: Malformed JSON, missing fields
- **422 Unprocessable Entity**: Business logic validation
- **500 Internal Server Error**: gRPC failures, server errors

### gRPC Errors

Handles connection failures, timeouts, and service unavailability with appropriate HTTP responses.

## Troubleshooting

### Common Issues

1. **Connection refused to restaurant**: Ensure Restaurant service is running
2. **Port already in use**: Change port in code or free up 3000
3. **Invalid JSON**: Ensure proper Content-Type header
4. **gRPC timeout**: Check network connectivity and service health

### Debug Mode

Run with debug logging:

```bash
cd go && GRPC_GO_LOG_VERBOSITY_LEVEL=99 GRPC_GO_LOG_SEVERITY_LEVEL=info go run ./order
```

### Performance Profiling

```bash
cd go && go tool pprof http://localhost:3000/debug/pprof/profile
```

## Future Enhancements

- Order persistence (database integration)
- Order status tracking and history
- Real-time order updates (WebSocket/gRPC streaming)
- User authentication and profiles
- Order queuing and processing
- Payment integration
- Email/SMS notifications
- Order analytics and reporting
- Multi-tenant support
- API versioning
- GraphQL API support