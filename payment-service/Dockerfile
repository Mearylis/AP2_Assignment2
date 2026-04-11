FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY gen-repo /app/gen-repo
COPY payment-service /app/payment-service

WORKDIR /app/payment-service
RUN go mod init payment_service || true
RUN go mod tidy
RUN go build -o main ./cmd/main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/payment-service/main .
COPY .env .
CMD ["./main"]
