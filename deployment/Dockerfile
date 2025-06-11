FROM golang:1.24.2

WORKDIR /app

# Install protoc and dependencies including ca-certificates for TLS/SSL support
RUN apt-get update && apt-get install -y protobuf-compiler ca-certificates

# Copy go.mod and go.sum
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the application
COPY . .

# Build the application
RUN go build -o main .

# Expose both gRPC and REST ports
EXPOSE 50051
EXPOSE 8001

CMD ["./main"]