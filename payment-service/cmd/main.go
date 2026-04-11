package main

import (
	"log"
	"net"
	"os"

	"github.com/joho/godotenv"
	"google.golang.org/grpc"
	
	pb "github.com/Mearylis/gen-repo/payment"
	grpc_delivery "payment_service/internal/delivery/grpc"
	"payment_service/internal/usecase"
)

func main() {
	_ = godotenv.Load("../.env") 
	
	port := os.Getenv("GRPC_SERVER_PORT")
	if port == "" {
		port = "50051"
	}

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	paymentUC := usecase.NewPaymentUseCase()
	paymentServer := grpc_delivery.NewPaymentServer(paymentUC)

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(grpc_delivery.LoggingInterceptor()),
	)
	pb.RegisterPaymentServiceServer(grpcServer, paymentServer)

	log.Printf("Payment Service listening at %v", lis.Addr())
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
