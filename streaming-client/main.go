package main

import (
	"context"
	"io"
	"log"
	"os"

	pb "github.com/Mearylis/gen-repo/order"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	_ = os.Setenv("GRPC_SERVER_ADDRESS", os.Getenv("GRPC_SERVER_ADDRESS")) // Trigger load or dummy
	addr := os.Getenv("GRPC_SERVER_ADDRESS")
	port := os.Getenv("GRPC_SERVER_PORT")
	if addr == "" { addr = "localhost" }
	if port == "" { port = "50052" }

	var conn *grpc.ClientConn
	conn, err := grpc.Dial(addr+":"+port, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("could not connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewOrderTrackingServiceClient(conn)

	req := &pb.OrderRequest{
		OrderId: "", // Subscribe to all updates
	}

	stream, err := client.SubscribeToOrderUpdates(context.Background(), req)
	if err != nil {
		log.Fatalf("Error subscribing: %v", err)
	}
	log.Println("Subscribed to Order Updates. Waiting for events...")

	for {
		update, err := stream.Recv()
		if err == io.EOF {
			log.Println("Stream closed by server.")
			break
		}
		if err != nil {
			log.Fatalf("Error receiving stream: %v", err)
		}
		
		var customerId, itemName string
		var amount int64
		if update.Details != nil {
			customerId = update.Details.CustomerId
			itemName = update.Details.ItemName
			amount = update.Details.Amount
		}
		log.Printf("[REAL-TIME UPDATE] OrderID: %s | Status: %s | Customer: %s | Item: %s | Amount: %d | Time: %v",
			update.OrderId, update.Status, customerId, itemName, amount, update.UpdatedAt.AsTime())
	}
}
