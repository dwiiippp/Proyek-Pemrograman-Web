# Multi-stage build for Go backend
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build binary
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/web

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata postgresql-client

WORKDIR /app

# Copy binary and assets
COPY --from=builder /app/server .
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/static ./static
COPY --from=builder /app/db ./db
COPY docker-entrypoint.sh .

RUN chmod +x docker-entrypoint.sh

# Expose port
EXPOSE 8080

# Run
ENTRYPOINT ["./docker-entrypoint.sh"]
