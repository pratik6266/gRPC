# gRPC Order Management System

A microservices-based order management system with implementations in both **Node.js** and **Go**, demonstrating gRPC for inter-service communication and REST API for external clients.

## 🏗️ Architecture

```
User → REST API → gRPC → Restaurant Service
       ↓              ↑
   Order Service   Response
```

- **Order Service**: REST API gateway that accepts user orders
- **Restaurant Service**: gRPC service that validates order feasibility
- **Utils/Shared**: Protocol buffer definitions and utilities

## 📁 Project Structure

```
grpc-monorepo/
├── node/                    # Node.js implementation
│   ├── packages/
│   │   ├── order/          # REST API service
│   │   ├── restaurant/     # gRPC service
│   │   └── utils/          # Shared utilities
│   ├── docker-compose.yml
│   ├── Dockerfile
│   ├── Makefile
│   └── README.md
├── go/                      # Go implementation
│   ├── order/              # REST API service
│   ├── restaurant/         # gRPC service
│   ├── utils/              # Shared utilities
│   ├── docker-compose.yml
│   ├── Dockerfile
│   ├── Makefile
│   ├── go.mod
│   └── README.md
└── README.md               # This file
```

## 🚀 Quick Start

Choose your preferred implementation:

### Node.js Implementation

```bash
cd node
make install
make dev-restaurant  # Terminal 1
make dev-order       # Terminal 2
```

### Go Implementation

```bash
cd go
make deps
make run-restaurant  # Terminal 1
make run-order       # Terminal 2
```

### Docker (Either Implementation)

```bash
# Node.js
cd node && make docker-run

# Go
cd go && make docker-run
```

## 📖 API Documentation

Both implementations provide identical APIs:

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

## 🛠️ Development

### Node.js Implementation

- **Framework**: Express.js, gRPC
- **Language**: JavaScript (ES6+)
- **Package Manager**: Yarn workspaces
- **Testing**: Jest (planned)
- **Linting**: ESLint (planned)

### Go Implementation

- **Framework**: net/http, gRPC
- **Language**: Go 1.21+
- **Package Manager**: Go modules
- **Testing**: Go testing package
- **Linting**: golangci-lint

### Available Commands

Each implementation has its own Makefile with commands like:

```bash
make help           # Show available commands
make deps           # Install dependencies
make build          # Build services
make test           # Run tests
make docker-run     # Run with Docker
make clean          # Clean artifacts
```

## 📚 Documentation

### Node.js Implementation
- **[Main README](node/README.md)**: Complete Node.js documentation
- **[Order Service](node/packages/order/README.md)**: REST API details
- **[Restaurant Service](node/packages/restaurant/README.md)**: gRPC service details
- **[Utils Package](node/packages/utils/README.md)**: Shared utilities

### Go Implementation
- **[Main README](go/README.md)**: Complete Go documentation
- **[Order Service](go/order/README.md)**: REST API details
- **[Restaurant Service](go/restaurant/README.md)**: gRPC service details
- **[Utils Package](go/utils/README.md)**: Shared utilities

## 🧪 Testing

### Node.js
```bash
cd node && make test
```

### Go
```bash
cd go && make test
```

## 🚢 Deployment

### Docker Compose

Both implementations include Docker Compose configurations:

- **Node.js**: Multi-stage build with Yarn workspaces
- **Go**: Multi-stage build with Go compiler

```bash
# Node.js
cd node && docker-compose up --build

# Go
cd go && docker-compose up --build
```

### Production Considerations

- Environment variable configuration
- Health checks and monitoring
- Logging aggregation
- SSL/TLS termination
- Load balancing
- Service discovery
- Circuit breakers and retries

## 🔍 Monitoring & Observability

### Health Checks
- Docker health checks for container orchestration
- Application health endpoints

### Logging
- Structured logging in both implementations
- Configurable log levels
- Request/response logging

### Metrics
- HTTP/gRPC request metrics
- Error rates and latency
- Business logic metrics

## 🤝 Contributing

1. Choose your preferred implementation (Node.js or Go)
2. Follow the language-specific development workflow
3. Ensure tests pass and code is formatted
4. Update documentation as needed
5. Submit a pull request

### Implementation Comparison

| Aspect | Node.js | Go |
|--------|---------|-----|
| **Performance** | Good for I/O | Excellent for CPU/compute |
| **Ecosystem** | Rich npm packages | Growing ecosystem |
| **Learning Curve** | JavaScript familiarity | New language concepts |
| **Deployment** | Single binary | Single binary |
| **Concurrency** | Event-driven | Goroutines |
| **Memory Usage** | Higher baseline | Lower baseline |
| **Development Speed** | Faster prototyping | More type safety |

## 📋 Roadmap

- [ ] Add comprehensive test suites
- [ ] Implement authentication/authorization
- [ ] Add order persistence with database
- [ ] Real-time order tracking (WebSocket/gRPC streaming)
- [ ] CI/CD pipeline setup
- [ ] API documentation (Swagger/OpenAPI)
- [ ] Rate limiting and circuit breakers
- [ ] Comprehensive monitoring and alerting
- [ ] Automated testing and deployment
- [ ] Database integration
- [ ] Order queuing and processing
- [ ] Distributed tracing
- [ ] Service mesh integration

## 📄 License

MIT License - see individual implementation directories for details.

## 🆘 Troubleshooting

### Common Issues

1. **Port conflicts**: Ensure ports 3000 and 50051 are available
2. **Service startup order**: Start Restaurant service before Order service
3. **Docker networking**: Services communicate via Docker networks
4. **Environment variables**: Check RESTAURANT_HOST/PORT settings

### Getting Help

1. Check implementation-specific READMEs
2. Review Docker logs
3. Check service health endpoints
4. Enable debug logging

### Performance Comparison

Run both implementations and compare:

```bash
# Load testing with hey (Go)
hey -n 1000 -c 10 http://localhost:3000/order \
  -d '{"orderId":"test","item":"pizza","quantity":1}'

# Or with artillery (Node.js)
artillery quick --count 1000 --num 10 http://localhost:3000/order \
  -d '{"orderId":"test","item":"pizza","quantity":1}'
```

## 🔗 Related Technologies

- [Protocol Buffers](https://developers.google.com/protocol-buffers)
- [gRPC](https://grpc.io/)
- [Docker](https://www.docker.com/)
- [Node.js](https://nodejs.org/) | [Go](https://golang.org/)
- [Yarn Workspaces](https://yarnpkg.com/features/workspaces) | [Go Modules](https://go.dev/ref/mod)