# Build stage
FROM golang:1.24-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download && go mod verify

# Copy source code
COPY . .

# Build the MCP server binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags='-w -s -extldflags "-static"' \
    -a -installsuffix cgo \
    -o mcp-server \
    ./cmd/mcp-server

# Runtime stage
FROM scratch

# Copy CA certificates for TLS
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy timezone data
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo

# Copy binary from builder stage  
COPY --from=builder /app/mcp-server /mcp-server

# Set environment variables
ENV PORT=8080
ENV MCP_TRANSPORT=http
ENV MCP_LOG_LEVEL=info
ENV MCP_AUTH_ENABLED=true

# Create non-root user (even though we're using scratch)
USER 65534:65534

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD ["/mcp-server", "health"]

# Set entrypoint
ENTRYPOINT ["/mcp-server"]

# Default command
CMD ["serve", "--transport=http", "--port=8080"]