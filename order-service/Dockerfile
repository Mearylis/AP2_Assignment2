FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY gen-repo /app/gen-repo
COPY order-service /app/order-service

WORKDIR /app/order-service
RUN go mod init order_service || true
RUN go mod tidy
RUN go build -o main ./cmd/main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/order-service/main .
COPY .env .
CMD ["./main"]
