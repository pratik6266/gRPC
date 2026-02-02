# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go/go.mod go/go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY go/ ./

# Build restaurant service
RUN CGO_ENABLED=0 GOOS=linux go build -o restaurant ./restaurant

# Build order service
RUN CGO_ENABLED=0 GOOS=linux go build -o order ./order

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy binaries
COPY --from=builder /app/restaurant .
COPY --from=builder /app/order .

# Expose ports
EXPOSE 3000 50051

# Default command (will be overridden in docker-compose)
CMD ["echo", "Use docker-compose to run services"]