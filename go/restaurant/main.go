package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"strings"

	"grpc-monorepo-go/utils"

	"google.golang.org/grpc"
)

type server struct {
	utils.UnimplementedRestaurantServiceServer
}

func (s *server) CheckOrder(ctx context.Context, req *utils.OrderRequest) (*utils.OrderResponse, error) {
	fmt.Printf("Checking order: %s, item: %s, quantity: %d\n", req.OrderId, req.Item, req.Quantity)

	possible := true
	message := "Order can be served."

	// Business logic: burgers limited to 5 per order
	if strings.ToLower(req.Item) == "burger" && req.Quantity > 5 {
		possible = false
		message = "Sorry, we cannot serve more than 5 burgers."
	}

	return &utils.OrderResponse{
		Possible: possible,
		Message:  message,
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	s := grpc.NewServer()
	utils.RegisterRestaurantServiceServer(s, &server{})

	fmt.Println("Restaurant gRPC server running on :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
