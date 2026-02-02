# Utils Package (Go)

This package contains shared utilities and protocol buffer definitions for the Go gRPC monorepo services.

## Overview

The utils package provides:

- Protocol buffer definitions for gRPC communication
- Generated Go code from proto files
- Shared types and interfaces

## Structure

```
go/utils/
├── order.proto          # Protocol buffer definitions
├── order.pb.go          # Generated protobuf messages
├── order_grpc.pb.go     # Generated gRPC service definitions
└── README.md           # This file
```

## Protocol Buffers

### order.proto

Defines the gRPC service interface between Order and Restaurant services:

```protobuf
service RestaurantService {
  rpc CheckOrder(OrderRequest) returns (OrderResponse);
}

message OrderRequest {
  string orderId = 1;
  string item = 2;
  int32 quantity = 3;
}

message OrderResponse {
  bool possible = 1;
  string message = 2;
}
```

## Generated Code

The `order.pb.go` and `order_grpc.pb.go` files are generated from the proto file using:

```bash
protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       utils/order.proto
```

## Usage

### Importing in Services

```go
import "grpc-monorepo-go/utils"

// Use the generated types
req := &utils.OrderRequest{
    OrderId:  "123",
    Item:     "pizza",
    Quantity: 2,
}

// Use the gRPC client
client := utils.NewRestaurantServiceClient(conn)
resp, err := client.CheckOrder(ctx, req)
```

## Development

### Modifying Proto Files

1. Edit `order.proto`
2. Regenerate Go code: `make build` or run protoc command
3. Update dependent services
4. Test the changes

### Adding New Messages/Services

1. Add to `order.proto`
2. Regenerate code
3. Implement in services
4. Update tests

## Dependencies

- `google.golang.org/protobuf`: Protocol buffer runtime
- `google.golang.org/grpc`: gRPC framework

## Scripts

- `go mod tidy`: Clean up dependencies
- `go generate`: Regenerate code (if configured)

## Contributing

When modifying proto definitions:

1. Follow protobuf best practices
2. Use consistent naming
3. Add comments for complex messages
4. Update this README
5. Test across all services