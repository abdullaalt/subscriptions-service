# syntax=docker/dockerfile:1

FROM golang:1.20-alpine AS builder

WORKDIR /app

# Копируем go.mod и go.sum и ставим зависимости
COPY go.mod go.sum ./
RUN go mod download

# Копируем весь код
COPY . .

# Собираем бинарник
RUN go build -o subscriptions-service cmd/server/main.go

# Минималистичный образ для запуска
FROM alpine:latest
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Копируем бинарь из builder
COPY --from=builder /app/subscriptions-service .

# Порт, который слушает приложение
EXPOSE 8080

CMD ["./subscriptions-service"]
