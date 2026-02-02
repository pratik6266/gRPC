# gRPC Order Management System

A microservices-based order management system using gRPC for inter-service communication and REST API for external clients.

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
├── packages/
│   ├── order/           # REST API service
│   │   ├── index.js
│   │   ├── package.json
│   │   └── README.md
│   ├── restaurant/      # gRPC service
│   │   ├── index.js
│   │   ├── package.json
│   │   └── README.md
│   └── utils/           # Shared utilities
│       ├── index.js
│       ├── proto/
│       ├── package.json
│       └── README.md
├── docker-compose.yml   # Docker orchestration
├── Dockerfile          # Container definition
├── Makefile           # Build automation
├── package.json       # Workspace configuration
├── yarn.lock          # Dependency lockfile
└── README.md          # This file
```

## 🚀 Quick Start

### Prerequisites

- Node.js 18+
- Yarn
- Docker & Docker Compose (for containerized deployment)

### Local Development

1. **Install dependencies:**
   ```bash
   make install
   # or: yarn install
   ```

2. **Start Restaurant service (in terminal 1):**
   ```bash
   make dev-restaurant
   # or: yarn workspace @grpc-monorepo/restaurant start
   ```

3. **Start Order service (in terminal 2):**
   ```bash
   make dev-order
   # or: yarn workspace @grpc-monorepo/order start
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
# or: docker-compose up --build

# Run in background
make docker-run-detached
# or: docker-compose up -d --build

# Stop services
make docker-stop
# or: docker-compose down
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

See `packages/utils/proto/order.proto` for service definitions.

## 🛠️ Development

### Available Commands

```bash
# Show all available commands
make help

# Development
make install          # Install dependencies
make dev              # Show dev commands
make dev-restaurant   # Start restaurant service
make dev-order        # Start order service

# Testing
make test             # Run all tests
make test-order       # Test order service
make test-restaurant  # Test restaurant service

# Code Quality
make lint             # Run linting
make format           # Format code

# Docker
make docker-build     # Build images
make docker-run       # Run services
make docker-stop      # Stop services
make docker-logs      # Show logs

# Cleanup
make clean            # Clean dependencies
make clean-docker     # Clean Docker resources

# Health Checks
make health-check     # Check service health
```

### Adding Dependencies

```bash
# Add to specific package
yarn workspace @grpc-monorepo/order add <package-name>

# Add to all packages
yarn add -W <package-name>
```

### Code Style

- Use ESLint for linting
- Follow standard JavaScript/Node.js conventions
- Add JSDoc comments for functions
- Write tests for new features

## 📚 Service Documentation

Detailed documentation for each service:

- **[Order Service](packages/order/README.md)**: REST API implementation and gRPC client
- **[Restaurant Service](packages/restaurant/README.md)**: gRPC server and business logic
- **[Utils Package](packages/utils/README.md)**: Shared utilities and proto definitions

## 🧪 Testing

### Running Tests

```bash
# All tests
make test

# Individual services
make test-order
make test-restaurant
make test-utils
```

### Test Coverage

Add tests for:
- API endpoints
- gRPC methods
- Error handling
- Business logic
- Integration scenarios

## 🚢 Deployment

### Docker Compose

The `docker-compose.yml` provides:

- Service isolation
- Health checks
- Proper startup order
- Network configuration
- Port mapping

### Environment Configuration

Set environment variables for different environments:

```bash
# Development
export NODE_ENV=development

# Production
export NODE_ENV=production
export RESTAURANT_HOST=restaurant-service.prod
```

### Production Checklist

- [ ] Configure environment variables
- [ ] Set up logging aggregation
- [ ] Configure monitoring
- [ ] Set up health checks
- [ ] Configure reverse proxy (nginx)
- [ ] Set up SSL/TLS
- [ ] Configure firewall rules
- [ ] Set up backup strategies

## 🔍 Monitoring & Observability

### Health Checks

- Docker health checks for service availability
- Application health endpoints (future enhancement)

### Logging

- Console logging for development
- Structured logging for production
- Log aggregation setup

### Metrics

Consider implementing:
- Request/response metrics
- Error rates
- gRPC call latency
- Service health metrics

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make changes with tests
4. Run `make lint` and `make test`
5. Submit a pull request

### Development Workflow

1. **Setup**: `make install`
2. **Develop**: Make changes to services
3. **Test**: `make test`
4. **Lint**: `make lint`
5. **Build**: `make docker-build`
6. **Deploy**: `make docker-run`

## 📋 Roadmap

- [ ] Add authentication/authorization
- [ ] Implement order persistence
- [ ] Add real-time order tracking
- [ ] Set up CI/CD pipeline
- [ ] Add API documentation (Swagger)
- [ ] Implement rate limiting
- [ ] Add comprehensive monitoring
- [ ] Set up automated testing
- [ ] Add database integration
- [ ] Implement order queuing

## 📄 License

ISC License - see package.json files for details.

## 🆘 Troubleshooting

### Common Issues

1. **Services won't start**: Check port availability (3000, 50051)
2. **gRPC connection failed**: Ensure Restaurant service is running
3. **Docker build fails**: Clear Docker cache and rebuild
4. **Dependencies issues**: Delete node_modules and run `make install`

### Getting Help

1. Check service-specific READMEs
2. Review Docker logs: `make docker-logs`
3. Check health: `make health-check`
4. Enable debug logging

### Debug Mode

```bash
# Enable gRPC debugging
NODE_DEBUG=grpc make dev-restaurant

# Enable all debugging
DEBUG=* make dev-order
```