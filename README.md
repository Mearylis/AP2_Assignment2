# Assignment 2 - gRPC Migration (Order & Payment)

This project migrates the communication between `Order Service` and `Payment Service` from REST to gRPC following a Contract-First approach using Protocol Buffers.

## Deliverables & Links
- **Proto Repository:** [https://github.com/Mearylis/proto-repo](https://github.com/Mearylis/proto-repo)
- **Generated Code Repository (Contract-First Flow):** [https://github.com/Mearylis/gen-repo](https://github.com/Mearylis/gen-repo)

## Architecture Overview
- **REST API:** `Order Service` exposes `POST /orders` REST API for external clients.
- **gRPC Internal Call:** `Order Service` internally calls `Payment Service` (`ProcessPayment` RPC) to clear payments.
- **gRPC Server-Side Streaming:** The `order-service` runs a secondary gRPC Server on port 50052 with a `SubscribeToOrderUpdates` endpoint. Real changes simulated in the UseCase trigger database events which are beamed in real-time onto the subscriber channel.
- **Clean Architecture Preserved:** The business logics (`domain/order.go`, `usecase/payment_usecase.go`) have 0 mentions of `pb.PaymentRequest` or `pb.OrderStatusUpdate`. We map the structures purely inside the Delivery/Infra layers.
- **Interceptor Middleware (Bonus):** The `Payment Service` uses a Unary Logging Interceptor to log RPC latencies in the terminal.

## How to Run Locally with Docker
1. Start the main services using docker-compose:
```bash
docker-compose up --build -d
```
2. You can check the logs of `payment-service` and `order-service` to observe initialization:
```bash
docker-compose logs -f
```
3. Test the Order Tracker (Server-side Streaming). Run the `streaming-client` component:
```bash
docker-compose run streaming-client
```
4. While the stream is listening, hit the REST endpoint to create an order:
```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"customer_id": "cust-001", "item_name": "Nvidia GPU Backpack", "amount": 1000}'
```
Notice the `payment-service` logs the interceptor duration, and the `streaming-client` yields real-time `PENDING` -> `PAID` -> `SHIPPED` channel updates!
