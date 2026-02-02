const express = require('express');
const grpc = require('@grpc/grpc-js');
const protoLoader = require('@grpc/proto-loader');
const path = require('path');

const { hello } = require('@grpc-monorepo/utils');

const app = express();
app.use(express.json());

// Load the proto file
const PROTO_PATH = path.join(__dirname, '../utils/proto/order.proto');
const packageDefinition = protoLoader.loadSync(PROTO_PATH, {
  keepCase: true,
  longs: String,
  enums: String,
  defaults: true,
  oneofs: true,
});
const restaurantProto = grpc.loadPackageDefinition(packageDefinition).restaurant;

// Create gRPC client
const restaurantHost = process.env.RESTAURANT_HOST || 'localhost';
const restaurantPort = process.env.RESTAURANT_PORT || '50051';
const client = new restaurantProto.RestaurantService(
  `${restaurantHost}:${restaurantPort}`,
  grpc.credentials.createInsecure()
);

// REST API endpoint for placing order
app.post('/order', (req, res) => {
  const { orderId, item, quantity } = req.body;

  if (!orderId || !item || !quantity) {
    return res.status(400).json({ error: 'Missing orderId, item, or quantity' });
  }

  // Call gRPC service
  client.CheckOrder({ orderId, item, quantity }, (err, response) => {
    if (err) {
      console.error('gRPC error:', err);
      return res.status(500).json({ error: 'Failed to check order with restaurant' });
    }

    res.json({
      orderId,
      item,
      quantity,
      possible: response.possible,
      message: response.message,
    });
  });
});

const PORT = 3000;
app.listen(PORT, () => {
  console.log(`Order REST API server running on port ${PORT}`);
});