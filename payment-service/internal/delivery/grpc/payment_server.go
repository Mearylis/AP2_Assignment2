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
		OrderId:       payment.OrderID,
		Amount:        payment.Amount,
	}, nil
}

func (s *PaymentServer) ListPayments(ctx context.Context, req *pb.ListPaymentsRequest) (*pb.ListPaymentsResponse, error) {
	payments, err := s.paymentUC.ListPayments(ctx, req.MinAmount, req.MaxAmount)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	var pbPayments []*pb.PaymentResponse
	for _, p := range payments {
		pbPayments = append(pbPayments, &pb.PaymentResponse{
			TransactionId: p.TransactionID,
			Status:        p.Status,
			ProcessedAt:   timestamppb.New(p.ProcessedAt),
			OrderId:       p.OrderID,
			Amount:        p.Amount,
		})
	}

	return &pb.ListPaymentsResponse{
		Payments: pbPayments,
	}, nil
}
