# Build stage
FROM golang:1.21-alpine AS builder

# Set working directory
WORKDIR /app

# Install git and ca-certificates (needed for fetching dependencies)
RUN apk update && apk add --no-cache git ca-certificates tzdata

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o jitoflow-backend \
    ./cmd/server

# Final stage
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates tzdata

# Create a non-root user
RUN addgroup -g 1001 -S jitoflow && \
    adduser -u 1001 -S jitoflow -G jitoflow

# Set working directory
WORKDIR /app

# Copy the binary from builder stage
COPY --from=builder /app/jitoflow-backend .

# Copy environment example file
COPY --from=builder /app/env.example .

# Change ownership of the app directory
RUN chown -R jitoflow:jitoflow /app

# Switch to non-root user
USER jitoflow

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/api/health || exit 1

# Run the application
CMD ["./jitoflow-backend"]
