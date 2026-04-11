FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY gen-repo /app/gen-repo
COPY streaming-client /app/streaming-client

WORKDIR /app/streaming-client
RUN go mod init streaming_client || true
RUN go mod tidy
RUN go build -o main ./main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/streaming-client/main .
CMD ["./main"]
