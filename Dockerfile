# Use the official Go image
FROM golang:1.24.1 AS builder

# Set working directory
WORKDIR /app

# Copy go.mod and source code
COPY go.mod ./
COPY main.go ./

# Build the Go app
RUN go build -o app

# Final image
FROM debian:bookworm

# Set working directory in the final container
WORKDIR /app

# Copy the binary from the builder stage
COPY --from=builder /app/app .

# Set entry point
ENTRYPOINT ["./app"]

# Expose port 8080
EXPOSE 8080