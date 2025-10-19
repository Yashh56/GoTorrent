# --- Stage 1: The Builder ---
# Use a Go version that matches your go.mod file
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Copy module files and download dependencies first for better caching
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Create a directory for the binaries
RUN mkdir -p ./bin

# --- THE FIX IS HERE ---
# The build paths now correctly point to your new directory structure.
RUN CGO_ENABLED=0 go build -o ./bin/gotorrentd ./goTorrentd/main.go
RUN CGO_ENABLED=0 go build -o ./bin/gotorrent ./cli/main.go

# --- Stage 2: The Final Image ---
# Use a minimal Alpine image for a small and secure final container
FROM alpine:latest

WORKDIR /app

# Copy only the compiled binaries from the builder stage
COPY --from=builder /app/bin/gotorrentd .
COPY --from=builder /app/bin/gotorrent .

# Create directories for data, which will be managed by Docker volumes
RUN mkdir /app/data
RUN mkdir /app/downloads

# Expose the ports for the API/WebSockets, RPC (CLI), and DHT
EXPOSE 8080
EXPOSE 5000
EXPOSE 6881/udp

# Set the command to run the daemon when the container starts.
# Note: We'll use command-line flags to tell the daemon where to store its data.
CMD ["./gotorrentd"]

