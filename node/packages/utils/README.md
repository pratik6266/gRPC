# Utils Package

This package contains shared utilities and common code used across the gRPC monorepo services.

## Overview

The `@grpc-monorepo/utils` package provides:

- Shared utility functions
- Protocol buffer definitions
- Common types and interfaces

## Structure

```
packages/utils/
├── index.js          # Main entry point with utility functions
├── proto/            # Protocol buffer definitions
│   └── order.proto   # gRPC service definitions for order processing
└── package.json      # Package configuration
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

## Usage

### Importing Utilities

```javascript
const { hello } = require('@grpc-monorepo/utils');

console.log(hello('World')); // Output: Hello, World!
```

### Using Proto Definitions

Services import the proto definitions for gRPC communication:

```javascript
const protoLoader = require('@grpc/proto-loader');
const path = require('path');

const PROTO_PATH = path.join(__dirname, '../utils/proto/order.proto');
// ... load and use proto
```

## Development

### Adding New Utilities

1. Add your function to `index.js`
2. Export it in the module.exports
3. Update this README if needed

### Modifying Proto Files

1. Edit the `.proto` files in the `proto/` directory
2. Regenerate any necessary code (if using code generation)
3. Update dependent services
4. Test the changes

## Testing

Run tests for this package:

```bash
# From project root
yarn workspace @grpc-monorepo/utils test

# Or using make
make test-utils
```

## Dependencies

- None (pure utilities)

## Scripts

- `test`: Run tests (currently just echoes no tests found)

## Contributing

When adding new utilities:

1. Follow existing code style
2. Add appropriate error handling
3. Update documentation
4. Add tests if applicable
5. Update package.json exports if needed