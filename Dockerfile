# Build Stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Install git and build dependencies
RUN apk add --no-cache git

# Copy go mod and sum files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o indexer cmd/main.go

# Run Stage
FROM alpine:latest

WORKDIR /app

# Add ca-certificates for external https calls
RUN apk --no-cache add ca-certificates

# Copy binary from builder
COPY --from=builder /app/indexer .

# Expose port (if you add an HTTP server later)
EXPOSE 8080

# Command to run
CMD ["./indexer"]
