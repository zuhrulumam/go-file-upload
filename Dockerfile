FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install git and swag for swagger generation
RUN apk add --no-cache git
RUN go install github.com/swaggo/swag/cmd/swag@latest

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Generate swagger docs and build the application
RUN swag init -g main.go --output docs
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o file-upload main.go

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# Copy the binary and docs from builder stage
COPY --from=builder /app/file-upload .
COPY --from=builder /app/docs ./docs

# Create uploads directory
RUN mkdir -p uploads

# Expose port
EXPOSE 8080

# Run the application
CMD ["./file-upload", "--port", "8080", "--upload-dir", "./uploads"]