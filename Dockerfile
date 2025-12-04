# Build stage
FROM golang:1.24.4-alpine AS builder

WORKDIR /build

# Копируем go.mod и go.sum
COPY go.mod go.sum ./

# Скачиваем зависимости
RUN go mod download

# Копируем весь код
COPY . .

# Добавляем Prometheus зависимости
RUN go get github.com/prometheus/client_golang/prometheus@latest && \
    go get github.com/prometheus/client_golang/prometheus/promauto@latest && \
    go get github.com/prometheus/client_golang/prometheus/promhttp@latest && \
    go mod tidy

# Собираем приложение
RUN CGO_ENABLED=0 GOOS=linux go build -o service ./services/order/cmd/service.go

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

# Копируем бинарник
COPY --from=builder /build/service .

# Копируем конфиги
COPY services/order/config /app/config

# Копируем миграции
COPY services/order/migrations /app/migrations

EXPOSE 8081

CMD ["/app/service", "-config=/app/config/config-docker.yaml"]

