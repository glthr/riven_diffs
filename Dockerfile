# Multi-stage build for Riven Image Viewer
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the image viewer
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o bin/navigator cmd/navigator/main.go

# Final stage
FROM alpine:latest

# Install runtime dependencies
RUN apk --no-cache add ca-certificates sqlite

# Create app user for security
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

# Set working directory
WORKDIR /app

# Copy the binary from builder stage
COPY --from=builder /app/bin/navigator ./bin/navigator

# Create directories for data
RUN mkdir -p /app/data/diffs /app/data/originals && \
    chown -R appuser:appgroup /app

# Switch to non-root user
USER appuser

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/ || exit 1

# Set environment variables
ENV DIFF_DIR=/app/data/diffs
ENV ORIGINAL_DIR=/app/data/originals
ENV PORT=8080

# Run the application
CMD ["./bin/navigator"]
