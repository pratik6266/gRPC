# Restaurant Service

A gRPC service that handles order validation and restaurant business logic.

## Overview

The Restaurant service provides gRPC endpoints for checking order feasibility. It implements business rules such as:

- Item availability
- Quantity limits
- Service capacity

## Architecture

- **Protocol**: gRPC
- **Language**: Node.js
- **Port**: 50051
- **Dependencies**: Utils package for shared proto definitions

## API

### CheckOrder

Validates whether a restaurant can fulfill a given order.

**Request**: `OrderRequest`
```protobuf
message OrderRequest {
  string orderId = 1;
  string item = 2;
  int32 quantity = 3;
}
```

**Response**: `OrderResponse`
```protobuf
message OrderResponse {
  bool possible = 1;
  string message = 2;
}
```

### Business Rules

Current implementation includes:

- **Pizza**: Always available, no quantity limits
- **Burger**: Limited to 5 units per order
- **Other items**: Assumed available (extendable)

## Usage

### Local Development

1. Start the service:
```bash
yarn workspace @grpc-monorepo/restaurant start
```

2. The service will be available at `localhost:50051`

### Docker

The service runs automatically in Docker Compose:

```bash
docker-compose up restaurant
```

### Testing the Service

Use grpcurl or similar tools to test gRPC endpoints:

```bash
# Install grpcurl
brew install grpcurl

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
packages/restaurant/
├── index.js          # Main service implementation
├── package.json      # Dependencies and scripts
└── README.md         # This file
```

### Adding Business Logic

1. Modify the `checkOrder` function in `index.js`
2. Add new validation rules
3. Update error messages
4. Test with various scenarios

### Extending the API

1. Add new RPC methods to `order.proto` in utils package
2. Implement the methods in `index.js`
3. Update client code in order service
4. Test the integration

## Dependencies

- `@grpc-monorepo/utils`: Shared utilities and proto definitions
- `@grpc/grpc-js`: gRPC implementation for Node.js
- `@grpc/proto-loader`: Proto file loading utility

## Scripts

- `start`: Start the gRPC server
- `test`: Run tests (placeholder)

## Error Handling

The service handles:

- Invalid requests (malformed data)
- Business rule violations
- Internal errors

All errors are returned as gRPC status codes with descriptive messages.

## Monitoring

### Health Checks

The service includes basic health check capabilities for Docker Compose orchestration.

### Logging

Console logging for:
- Server startup
- Incoming requests
- Business rule evaluations
- Errors

## Testing

### Unit Tests

Add tests in a `test/` directory and update package.json scripts.

### Integration Tests

Test with the Order service to ensure end-to-end functionality.

### Load Testing

Use tools like `ghz` for gRPC load testing:

```bash
ghz --insecure \
  --proto packages/utils/proto/order.proto \
  --call restaurant.RestaurantService.CheckOrder \
  --data '{"orderId":"test","item":"pizza","quantity":1}' \
  localhost:50051
```

## Deployment

### Docker

Built as part of the monorepo Dockerfile with health checks.

### Production Considerations

- Add authentication/authorization
- Implement rate limiting
- Add metrics collection
- Configure logging levels
- Set up monitoring/alerting

## Troubleshooting

### Common Issues

1. **Port already in use**: Change port in code or free up 50051
2. **Proto loading errors**: Check proto file paths and syntax
3. **Connection refused**: Ensure service is running and accessible

### Debug Mode

Run with Node.js debug flags:

```bash
NODE_DEBUG=grpc yarn workspace @grpc-monorepo/restaurant start
```