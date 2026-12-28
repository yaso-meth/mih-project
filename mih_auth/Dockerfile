# Stage 1: Build the compiled binary
FROM golang:alpine AS builder

WORKDIR /app

# Copy dependency files and source code
COPY go.mod ./
RUN go mod download

COPY . .

# Build a statically linked Linux binary
RUN CGO_ENABLED=0 GOOS=linux go build -o server main.go

# Stage 2: Minimal runtime environment
FROM alpine:latest

WORKDIR /app

# Copy the compiled binary from the builder stage
COPY --from=builder /app/server /usr/local/bin/server

EXPOSE 8080

CMD ["server"]
