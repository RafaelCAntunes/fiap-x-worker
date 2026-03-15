FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git gcc musl-dev ffmpeg
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/worker/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates ffmpeg 

WORKDIR /root/
COPY --from=builder /app/main .
RUN chmod +x ./main

ENV APP_ENV=production
CMD ["./worker"]