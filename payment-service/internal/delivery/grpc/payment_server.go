package grpc

import (
	"context"
	pb "github.com/Mearylis/gen-repo/payment"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
	"payment_service/internal/usecase"
)

type PaymentServer struct {
	pb.UnimplementedPaymentServiceServer
	paymentUC usecase.PaymentUseCase
}

func NewPaymentServer(paymentUC usecase.PaymentUseCase) *PaymentServer {
	return &PaymentServer{paymentUC: paymentUC}
}

func (s *PaymentServer) ProcessPayment(ctx context.Context, req *pb.PaymentRequest) (*pb.PaymentResponse, error) {
	if req.Amount <= 0 {
		return nil, status.Error(codes.InvalidArgument, "amount must be greater than zero")
	}

	payment, err := s.paymentUC.ProcessPayment(ctx, req.OrderId, req.Amount)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &pb.PaymentResponse{
		TransactionId: payment.TransactionID,
		Status:        payment.Status,
		ProcessedAt:   timestamppb.New(payment.ProcessedAt),
	}, nil
}
