# Build Stage
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Copy the source code
COPY . .

# Download dependencies and build a statically linked binary
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o ticket-system .

# Execution Stage
FROM alpine:3.19

# Add ca-certificates and tzdata for TLS/Timezones
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# Create a writable directory for the SQLite database
RUN mkdir -p /app/db && chmod 777 /app/db

# Copy the binary from the builder stage
COPY --from=builder /app/ticket-system .

# Expose the API port
EXPOSE 8080

# Run the service
CMD ["./ticket-system"]
