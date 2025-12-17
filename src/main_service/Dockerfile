# Stage 1: Build the application
FROM golang:1.25-alpine AS builder
WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./
# Download dependencies
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the executable
RUN CGO_ENABLED=0 GOOS=linux go build -o /main_service main.go

# Stage 2: Create the final lean image
FROM alpine:latest
# Install ca-certificates for HTTPS calls (if any)
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root/
# Copy the built executable from the builder stage
COPY --from=builder /main_service .

# Set the entry point
CMD ["./main_service"]