# Use the official Go image as base
FROM golang:1.24.3-alpine AS builder

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# # Build the application
# RUN go build -o main ./cmd/server

# # Use a minimal alpine image for the final stage
# FROM alpine:latest

# # Install ca-certificates for HTTPS requests
# RUN apk --no-cache add ca-certificates

# # Set working directory
# WORKDIR /root/

# # Copy the binary from builder stage
# COPY --from=builder /app/main .

# # Expose port 8080
# EXPOSE 8080

# # Run the application
# CMD ["./main"]