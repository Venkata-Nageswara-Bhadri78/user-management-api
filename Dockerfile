# Stage 1: Build the Go binary
FROM golang:1.22-alpine AS builder

# Install git for fetching dependencies if needed
RUN apk add --no-cache git

WORKDIR /app

# Copy go.mod and go.sum files
COPY go.mod go.sum* ./

# Download dependencies (if they exist yet, else it will skip or succeed)
RUN if [ -f go.mod ]; then go mod download; fi

# Copy source code
COPY . .

# Build the Go application
RUN CGO_ENABLED=0 GOOS=linux go build -o main cmd/server/main.go

# Stage 2: Final lightweight runner image
FROM alpine:latest

RUN apk --no-cache add ca-certificates curl

WORKDIR /app

# Copy the binary from builder
COPY --from=builder /app/main .

# Copy database migrations
COPY --from=builder /app/db/migrations ./db/migrations/

# Expose the API port
EXPOSE 8080

# Run the application
CMD ["./main"]
