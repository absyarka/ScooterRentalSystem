# Scooter Rental System - Order Service

Микросервис для управления офферами и заказами в системе аренды самокатов.

## 🏗️ Архитектура

Проект реализован на **Go** с использованием:
- **Echo v4** - HTTP фреймворк
- **PostgreSQL** - основная база данных
- **pgx/v5** - драйвер для PostgreSQL
- **Zap** - структурированное логирование
- **Prometheus + Grafana** - мониторинг и метрики

### Структура проекта

```
services/order/
├── cmd/
│   └── service.go              # Точка входа
├── config/
│   ├── config-local.yaml       # Конфигурация для локальной разработки
│   └── config-docker.yaml      # Конфигурация для Docker
├── internal/
│   ├── config/                 # Загрузка конфигурации
│   ├── http/
│   │   ├── handlers/           # HTTP обработчики
│   │   └── router.go           # Роутинг
│   ├── models/                 # Модели данных
│   ├── repository/             # Слой работы с БД
│   ├── server/                 # Инициализация сервера
│   ├── usecases/               # Бизнес-логика
│   └── utils/                  # Утилиты
└── migrations/
    └── 001_init.sql            # SQL миграции
```

## 🚀 Запуск

### С помощью Docker Compose (рекомендуется)

```bash
# Запуск всех сервисов
docker-compose up --build

# В фоновом режиме
docker-compose up -d --build

# Остановка
docker-compose down
```

После запуска:
- **Order Service:** http://localhost:8081
- **PostgreSQL:** localhost:5432
- **Prometheus:** http://localhost:9090
- **Grafana:** http://localhost:3000 (admin/admin)

### Локальная разработка

1. **Установите зависимости:**

```bash
go mod download
```

2. **Запустите PostgreSQL:**

```bash
docker-compose up postgres -d
```

3. **Примените миграции:**

```bash
psql -h localhost -U postgres -d scooter_db -f services/order/migrations/001_init.sql
```

4. **Запустите сервис:**

```bash
go run services/order/cmd/service.go -config=services/order/config/config-local.yaml
```

## 📡 API Endpoints

### Health Check

```bash
GET /health
```

**Ответ:**
```json
{
  "status": "ok"
}
```

### Prometheus Metrics

```bash
GET /metrics
```

**Ответ:** Текстовый формат метрик Prometheus

## 📊 Мониторинг

Система включает полный стек мониторинга с Prometheus и Grafana.

### Быстрый доступ:

1. **Grafana Dashboard:** http://localhost:3000
   - Логин: `admin`
   - Пароль: `admin`
   - Дашборд "Order Service - Performance Dashboard" загружается автоматически

2. **Prometheus UI:** http://localhost:9090
   - Просмотр метрик и запросов

3. **Метрики Order Service:** http://localhost:8081/metrics
   - Raw метрики в формате Prometheus

### Доступные метрики:

- **RPS** - запросов в секунду
- **Latency** - p50, p95, p99 перцентили
- **Error Rate** - процент ошибок 5xx
- **HTTP Status Codes** - распределение статус кодов
- **Go Runtime** - goroutines, memory usage

📖 **Подробная документация:** см. [MONITORING.md](MONITORING.md)

## 🧪 Тестирование

### Примеры запросов с curl

```bash
# Health check
curl http://localhost:8081/health
```

## 🗄️ База данных

### Схема

**Таблица `offers`:**
- `id` - VARCHAR(36), первичный ключ
- `user_id` - ID пользователя
- `scooter_id` - ID самоката
- `zone_id` - ID тарифной зоны
- `price_per_minute` - Цена за минуту
- `price_unlock` - Цена разблокировки
- `deposit` - Депозит
- `created_at` - Время создания
- `expires_at` - Время истечения (TTL)

**Таблица `orders`:**
- `id` - VARCHAR(36), первичный ключ
- `offer_id` - Ссылка на оффер (FK)
- `start_time` - Время начала поездки
- `finish_time` - Время окончания поездки
- `created_at` - Время создания
- `updated_at` - Время обновления

**Таблица `idempotency_keys`:**
- `id` - SERIAL, первичный ключ
- `key` - VARCHAR(255) (idempotency_key из body)
- `operation` - Тип операции
- `result` - Сохраненный результат операции (JSON)
- `created_at` - Время создания (TTL: 24 часа)

### Индексы

Созданы индексы для оптимизации запросов:
- `idx_offers_user_id` - по user_id
- `idx_offers_scooter_id` - по scooter_id
- `idx_offers_expires_at` - по expires_at
- `idx_offers_user_scooter` - составной индекс
- `idx_orders_offer_id` - по offer_id
- `idx_idempotency_created_at` - для очистки старых ключей

## 📝 Конфигурация

Конфигурация задается через YAML файлы:

```yaml
service:
  host: 0.0.0.0
  port: 8081
  env: local

postgres:
  host: localhost
  port: 5432
  user: postgres
  password: postgres
  db: scooter_db
```

## 🔧 Разработка

### Добавление новых зависимостей

```bash
go get github.com/package/name
go mod tidy
```

### Проверка кода

```bash
go fmt ./...
go vet ./...
```

### Сборка

```bash
go build -o service ./services/order/cmd/service.go
```

## 👥 Команда

Команда 1 - Система аренды самокатов
