# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache gcc musl-dev sqlite-dev

# Copy go mod and sum files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=1 GOOS=linux go build -o main ./cmd/server/main.go

# Final stage
FROM alpine:latest

WORKDIR /root/

# Install sqlite and certificates
RUN apk add --no-cache sqlite-libs ca-certificates

# Copy binary and UI files
COPY --from=builder /app/main .
COPY --from=builder /app/ui ./ui
COPY --from=builder /app/.env .

# Expose port
EXPOSE 8080

# Run the app
CMD ["./main"]
