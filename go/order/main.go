package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"grpc-monorepo-go/utils"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type OrderRequest struct {
	OrderID  string `json:"orderId"`
	Item     string `json:"item"`
	Quantity int32  `json:"quantity"`
}

type OrderResponse struct {
	OrderID  string `json:"orderId"`
	Item     string `json:"item"`
	Quantity int32  `json:"quantity"`
	Possible bool   `json:"possible"`
	Message  string `json:"message"`
}

func checkOrderHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req OrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.OrderID == "" || req.Item == "" || req.Quantity == 0 {
		http.Error(w, "Missing orderId, item, or quantity", http.StatusBadRequest)
		return
	}

	// Connect to restaurant service
	restaurantHost := os.Getenv("RESTAURANT_HOST")
	if restaurantHost == "" {
		restaurantHost = "localhost"
	}
	restaurantPort := os.Getenv("RESTAURANT_PORT")
	if restaurantPort == "" {
		restaurantPort = "50051"
	}

	conn, err := grpc.Dial(restaurantHost+":"+restaurantPort, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Printf("Failed to connect to restaurant service: %v", err)
		http.Error(w, "Failed to connect to restaurant service", http.StatusInternalServerError)
		return
	}
	defer conn.Close()

	client := utils.NewRestaurantServiceClient(conn)

	resp, err := client.CheckOrder(context.Background(), &utils.OrderRequest{
		OrderId:  req.OrderID,
		Item:     req.Item,
		Quantity: req.Quantity,
	})
	if err != nil {
		log.Printf("gRPC error: %v", err)
		http.Error(w, "Failed to check order with restaurant", http.StatusInternalServerError)
		return
	}

	// Return response
	response := OrderResponse{
		OrderID:  req.OrderID,
		Item:     req.Item,
		Quantity: req.Quantity,
		Possible: resp.Possible,
		Message:  resp.Message,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	port := ":3000"
	http.HandleFunc("/order", checkOrderHandler)
	fmt.Printf("Order REST API server running on %s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
