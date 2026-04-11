package main

import (
	"log"
	"net"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/Mearylis/gen-repo/order"
	grpc_delivery "order_service/internal/delivery/grpc"
	"order_service/internal/delivery/rest"
	"order_service/internal/infrastructure/grpc_client"
	"order_service/internal/usecase"
)

func main() {
	_ = godotenv.Load("../.env")

	paymentAddr := os.Getenv("GRPC_SERVER_ADDRESS")
	paymentPort := os.Getenv("GRPC_SERVER_PORT") // of payment service
	if paymentAddr == "" {
		paymentAddr = "localhost"
	}
	if paymentPort == "" {
		paymentPort = "50051"
	}

	// Connect to Payment Service via gRPC
	conn, err := grpc.Dial(paymentAddr+":"+paymentPort, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	paymentClient := grpc_client.NewPaymentClient(conn)

	// Setup Usecase
	orderUC := usecase.NewOrderUseCase(paymentClient)

	// Setup REST API using Gin
	router := gin.Default()
	rest.NewOrderHandler(router, orderUC)

	restPort := os.Getenv("REST_SERVER_PORT")
	if restPort == "" {
		restPort = "8080"
	}
	go func() {
		log.Printf("Starting Order REST API on port %s", restPort)
		if err := router.Run(":" + restPort); err != nil {
			log.Fatalf("Failed to run REST server: %v", err)
		}
	}()

	// Setup gRPC Tracking Server
	grpcPort := "50052" 
	lis, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	grpcServer := grpc.NewServer()
	
	trackingServer := grpc_delivery.NewTrackingServer(orderUC)
	pb.RegisterOrderTrackingServiceServer(grpcServer, trackingServer)

	log.Printf("Order Service gRPC starting at %v", lis.Addr())
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
