package grpc_client

import (
	"context"
	pb "github.com/Mearylis/gen-repo/payment"
	"google.golang.org/grpc"
	"log"
)

type PaymentClient struct {
	client pb.PaymentServiceClient
}

func NewPaymentClient(conn *grpc.ClientConn) *PaymentClient {
	return &PaymentClient{
		client: pb.NewPaymentServiceClient(conn),
	}
}

func (c *PaymentClient) ProcessPayment(ctx context.Context, orderID string, amount int64) (*pb.PaymentResponse, error) {
	req := &pb.PaymentRequest{
		OrderId: orderID,
		Amount:  amount,
	}
	resp, err := c.client.ProcessPayment(ctx, req)
	if err != nil {
		log.Printf("Failed to process payment via gRPC: %v", err)
		return nil, err
	}
	return resp, nil
}
