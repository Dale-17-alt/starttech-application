
# Stage 1: Build the Go application
FROM golang:1.27.4-alpine AS builder

WORKDIR /app

# Install certificates and Git
RUN apk add --no-cache ca-certificates git

# Copy Go dependency files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the backend source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o backend-api ./cmd/api

# Stage 2: Create a smaller production image
FROM alpine:3.22

# Install certificates and timezone data
RUN apk add --no-cache ca-certificates tzdata

# Create a non-root application user
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

WORKDIR /app

# Copy the compiled application
COPY --from=builder /app/backend-api /app/backend-api

# Run as a non-root user
USER appuser

# Application port
EXPOSE 8080

# Start the application
ENTRYPOINT ["/app/backend-api"]
