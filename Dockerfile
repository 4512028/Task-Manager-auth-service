# ======================================================
# STAGE 1: Build the Go binary
# ======================================================
FROM golang:1.25.1-alpine AS builder

# Install CA certificates (needed for HTTPS requests)
RUN apk --no-cache add ca-certificates tzdata

# Set working directory
WORKDIR /app

# Copy go.mod and go.sum first (to leverage Docker layer caching)
COPY go.mod go.sum ./

# Download dependencies only
RUN go mod download

# Copy source code
COPY . .

# Build the binary (optimized flags for small static binary)
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o auth-service ./cmd/main.go

# ======================================================
# STAGE 2: Create the minimal runtime image
# ======================================================
FROM alpine:3.20

# Add CA certificates and timezone data (required for many apps)
RUN apk --no-cache add ca-certificates tzdata

# Set working directory
WORKDIR /app

# Copy the compiled binary
COPY --from=builder /app/auth-service .

# Copy env file (optional — ideally inject via env vars)
COPY .env .

# Ensure the binary is executable
RUN chmod +x ./auth-service

# Expose application port
EXPOSE 8080

# Run the binary
ENTRYPOINT ["./auth-service"]
