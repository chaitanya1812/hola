# ---- build stage ----
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Install git (needed for some modules)
RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -o auth-service ./services/auth-service/cmd/server

# ---- runtime stage ----
FROM alpine:3.19

WORKDIR /app

# certificates for HTTPS calls
RUN apk add --no-cache ca-certificates

COPY --from=builder /app/auth-service .

EXPOSE 8585

CMD ["./auth-service"]