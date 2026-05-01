package main

import (
	"log"
	"net"
	"os"

	"github.com/joho/godotenv"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	
	pb "github.com/Mearylis/gen-repo/payment"
	grpc_delivery "payment_service/internal/delivery/grpc"
	"payment_service/internal/repository"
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

	paymentRepo := repository.NewPaymentRepository()
	paymentUC := usecase.NewPaymentUseCase(paymentRepo)
	paymentServer := grpc_delivery.NewPaymentServer(paymentUC)

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(grpc_delivery.LoggingInterceptor()),
	)
	pb.RegisterPaymentServiceServer(grpcServer, paymentServer)

	// Enable gRPC reflection
	reflection.Register(grpcServer)

	log.Printf("Payment Service listening at %v", lis.Addr())
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
