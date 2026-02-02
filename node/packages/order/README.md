# Order Service

A REST API service that handles order requests and communicates with the Restaurant service via gRPC.

## Overview

The Order service provides a RESTful API for users to place orders. It acts as the entry point for the system, validating requests and coordinating with the Restaurant service to check order feasibility.

## Architecture

- **API**: REST (Express.js)
- **Language**: Node.js
- **Port**: 3000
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
yarn workspace @grpc-monorepo/order start
```

3. API will be available at `http://localhost:3000`

### Docker

Runs automatically in Docker Compose:

```bash
docker-compose up order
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

- **3000**: REST API port

## Development

### Project Structure

```
packages/order/
├── index.js          # Main API server and gRPC client
├── package.json      # Dependencies and scripts
└── README.md         # This file
```

### Adding API Endpoints

1. Define new routes in `index.js`
2. Add request validation
3. Implement business logic
4. Add error handling
5. Update this README

### Modifying gRPC Communication

1. Update proto definitions in utils package
2. Modify client creation and calls in `index.js`
3. Handle new response types
4. Test integration

## Dependencies

- `@grpc-monorepo/utils`: Shared utilities and proto definitions
- `@grpc/grpc-js`: gRPC client implementation
- `@grpc/proto-loader`: Proto file loading utility
- `express`: Web framework for REST API

## Scripts

- `start`: Start the REST API server
- `test`: Run tests (placeholder)

## Error Handling

### API Errors

- **400 Bad Request**: Missing or invalid request data
- **500 Internal Server Error**: gRPC communication failures or server errors

### gRPC Errors

Handles connection failures, timeouts, and service unavailability with appropriate HTTP responses.

## Middleware

### Request Parsing

- JSON body parsing with Express built-in middleware
- No authentication/authorization currently implemented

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

Add tests for:
- Request validation
- gRPC client interactions
- Error handling
- Response formatting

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

Built as part of the monorepo Dockerfile with proper service dependencies.

### Production Considerations

- Add API authentication/authorization
- Implement rate limiting
- Add request/response logging
- Set up API documentation (Swagger/OpenAPI)
- Configure CORS if needed
- Add health check endpoints
- Implement graceful shutdown

## Monitoring

### Health Checks

Add endpoints like `GET /health` for monitoring.

### Logging

Console logging for:
- Server startup
- API requests
- gRPC calls
- Errors and responses

### Metrics

Consider adding:
- Request count and latency
- Error rates
- gRPC call metrics

## Troubleshooting

### Common Issues

1. **Connection refused to restaurant**: Ensure Restaurant service is running
2. **Port already in use**: Change port in code or free up 3000
3. **Proto loading errors**: Check proto file paths
4. **Invalid JSON**: Ensure proper Content-Type header

### Debug Mode

Run with Node.js debug flags:

```bash
DEBUG=* yarn workspace @grpc-monorepo/order start
```

Or use node inspector:

```bash
node --inspect packages/order/index.js
```

## Future Enhancements

- Order persistence (database integration)
- Order status tracking
- User authentication
- Order history
- Real-time order updates (WebSocket/gRPC streaming)
- Payment integration
- Order queuing and processing