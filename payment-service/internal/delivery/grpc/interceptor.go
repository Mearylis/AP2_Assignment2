package grpc

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
)

func LoggingInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		start := time.Now()
		
		// Call handler
		resp, err := handler(ctx, req)
		
		duration := time.Since(start)
		log.Printf("[PaymentService] method: %s | duration: %v | error: %v", info.FullMethod, duration, err)
		
		return resp, err
	}
}
