FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o enrollment-service ./cmd/api

FROM alpine:3.20
WORKDIR /app
COPY --from=builder /app/enrollment-service .
EXPOSE 8004
CMD ["./enrollment-service"]