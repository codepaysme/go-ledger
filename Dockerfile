# Stage 1: Build the Go binary
FROM golang:1.26-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /go-ledger-api ./cmd/api

# Stage 2: Minimal runtime image
FROM alpine:3.20
WORKDIR /app
COPY --from=builder /go-ledger-api /app/go-ledger-api

EXPOSE 8080
CMD ["/app/go-ledger-api"]