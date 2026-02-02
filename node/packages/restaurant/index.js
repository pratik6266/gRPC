const grpc = require('@grpc/grpc-js');
const protoLoader = require('@grpc/proto-loader');
const path = require('path');

const { hello } = require('@grpc-monorepo/utils');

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

// Implement the CheckOrder method
function checkOrder(call, callback) {
  const { orderId, item, quantity } = call.request;
  console.log(`Checking order: ${orderId}, item: ${item}, quantity: ${quantity}`);

  // Simple logic: assume pizza is available, burger might not be
  let possible = true;
  let message = 'Order can be served.';

  if (item.toLowerCase() === 'burger' && quantity > 5) {
    possible = false;
    message = 'Sorry, we cannot serve more than 5 burgers.';
  }

  callback(null, { possible, message });
}

// Start the gRPC server
function main() {
  const server = new grpc.Server();
  server.addService(restaurantProto.RestaurantService.service, {
    CheckOrder: checkOrder,
  });

  const port = '0.0.0.0:50051';
  server.bindAsync(port, grpc.ServerCredentials.createInsecure(), (err, port) => {
    if (err) {
      console.error('Failed to bind server:', err);
      return;
    }
    console.log(`Restaurant gRPC server running on ${port}`);
    server.start();
  });
}

main();