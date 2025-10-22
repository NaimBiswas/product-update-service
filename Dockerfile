# ---- Build Stage ----
    FROM golang:1.24-alpine AS builder

    WORKDIR /app
    
    COPY go.mod go.sum ./
    RUN go mod download
    
    COPY . .
    RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main cmd/server/main.go
    
    # ---- Final Stage ----
    FROM alpine:latest
    
    # Install CA certificates for HTTPS
    RUN apk --no-cache add ca-certificates curl
    
    # Create non-root user
    RUN addgroup -S app && adduser -S app -G app
    
    # Use a safe working directory
    WORKDIR /home/app
    
    # Copy binary and env file
    COPY --from=builder /app/main .
    COPY .env .  # optional if exists
    
    # Adjust ownership (important!)
    RUN chown -R app:app /home/app
    
    USER app
    
    EXPOSE 8080
    
    # Health check endpoint
    HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
        CMD curl -f http://localhost:8080/health || exit 1
    
    CMD ["./main"]
    