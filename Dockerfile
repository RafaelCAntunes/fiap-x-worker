FROM golang:1.24-alpine AS builder


RUN apk add --no-cache git
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o worker ./cmd/worker/main.go

# Estágio Final
FROM alpine:latest
RUN apk add --no-cache ffmpeg ca-certificates

WORKDIR /root/
COPY --from=builder /app/worker .

ENV APP_ENV=production
CMD ["./worker"]