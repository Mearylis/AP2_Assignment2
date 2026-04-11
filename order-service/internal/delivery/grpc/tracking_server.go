package grpc

import (
	"log"
	pb "github.com/Mearylis/gen-repo/order"
	"google.golang.org/protobuf/types/known/timestamppb"
	"order_service/internal/usecase"
)

type TrackingServer struct {
	pb.UnimplementedOrderTrackingServiceServer
	orderUC usecase.OrderUseCase
}

func NewTrackingServer(orderUC usecase.OrderUseCase) *TrackingServer {
	return &TrackingServer{orderUC: orderUC}
}

func (s *TrackingServer) SubscribeToOrderUpdates(req *pb.OrderRequest, stream pb.OrderTrackingService_SubscribeToOrderUpdatesServer) error {
	log.Printf("Client subscribed to order updates for OrderID filter (if any): %s", req.OrderId)
	updatesChan := s.orderUC.GetUpdatesChannel()

	for {
		select {
		case update := <-updatesChan:
			if req.OrderId != "" && update.OrderID != req.OrderId {
				continue
			}

			err := stream.Send(&pb.OrderStatusUpdate{
				OrderId:   update.OrderID,
				Status:    update.Status,
				UpdatedAt: timestamppb.New(update.UpdatedAt),
				Details: &pb.OrderDetails{
					CustomerId: update.Order.CustomerID,
					ItemName:   update.Order.ItemName,
					Amount:     update.Order.Amount,
				},
			})

			if err != nil {
				log.Printf("Error sending to stream: %v", err)
				return err 
			}
			
		case <-stream.Context().Done():
			log.Printf("Client disconnected from streaming updates")
			return nil
		}
	}
}
