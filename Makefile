.PHONY: test test-unit test-integration test-coverage test-race test-verbose clean help

# Цвета для вывода
GREEN  := \033[0;32m
YELLOW := \033[0;33m
RED    := \033[0;31m
NC     := \033[0m # No Color

help: ## Показать справку
	@echo "$(GREEN)Доступные команды:$(NC)"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(YELLOW)%-20s$(NC) %s\n", $$1, $$2}'

test: ## Запустить все тесты
	@echo "$(GREEN)Запуск всех тестов...$(NC)"
	go test ./... -v

test-unit: ## Запустить только unit-тесты (без интеграционных)
	@echo "$(GREEN)Запуск unit-тестов...$(NC)"
	go test ./... -short -v

test-integration: ## Запустить интеграционные тесты (требуется docker-compose up)
	@echo "$(GREEN)Запуск интеграционных тестов...$(NC)"
	@echo "$(YELLOW)Убедитесь что docker-compose запущен: docker-compose up -d$(NC)"
	go test ./services/order/tests/integration -v -run TestLocal

test-coverage: ## Запустить тесты с отчетом о покрытии
	@echo "$(GREEN)Генерация отчета о покрытии...$(NC)"
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)Отчет сохранен в coverage.html$(NC)"
	go tool cover -func=coverage.out

test-coverage-summary: ## Показать краткую сводку покрытия
	@echo "$(GREEN)Сводка покрытия кода:$(NC)"
	go test ./... -cover

test-race: ## Запустить тесты с race detector
	@echo "$(GREEN)Запуск тестов с race detector...$(NC)"
	go test ./... -race -v

test-verbose: ## Запустить тесты с подробным выводом
	@echo "$(GREEN)Запуск тестов с подробным выводом...$(NC)"
	go test ./... -v -count=1

test-handlers: ## Запустить тесты handlers
	@echo "$(GREEN)Запуск тестов handlers...$(NC)"
	go test ./services/order/internal/http/handlers -v

test-usecases: ## Запустить тесты usecases
	@echo "$(GREEN)Запуск тестов usecases...$(NC)"
	go test ./services/order/internal/usecases/... -v

test-repository: ## Запустить тесты repository
	@echo "$(GREEN)Запуск тестов repository...$(NC)"
	go test ./services/order/internal/repository -v

test-models: ## Запустить тесты models
	@echo "$(GREEN)Запуск тестов models...$(NC)"
	go test ./services/order/internal/http/models -v
	go test ./services/order/internal/usecases/offers/models -v

test-quick: ## Быстрый запуск тестов (без кеширования)
	@echo "$(GREEN)Быстрый запуск тестов...$(NC)"
	go test ./... -short -count=1

test-timeout: ## Запустить тесты с таймаутом
	@echo "$(GREEN)Запуск тестов с таймаутом 30s...$(NC)"
	go test ./... -timeout 30s -v

bench: ## Запустить бенчмарки
	@echo "$(GREEN)Запуск бенчмарков...$(NC)"
	go test ./... -bench=. -benchmem

clean: ## Очистить артефакты тестов
	@echo "$(GREEN)Очистка артефактов...$(NC)"
	rm -f coverage.out coverage.html
	go clean -testcache

# Docker команды для тестового окружения
docker-test-up: ## Запустить тестовое окружение в Docker
	@echo "$(GREEN)Запуск тестового окружения...$(NC)"
	@echo "$(YELLOW)TODO: Создать docker-compose.test.yml$(NC)"
	# docker-compose -f docker-compose.test.yml up -d

docker-test-down: ## Остановить тестовое окружение
	@echo "$(GREEN)Остановка тестового окружения...$(NC)"
	# docker-compose -f docker-compose.test.yml down

docker-test-logs: ## Показать логи тестового окружения
	# docker-compose -f docker-compose.test.yml logs -f

docker:
	@echo "$(GREEN)Запуск docker compose...$(NC)"
	docker-compose up --build

# Линтеры и проверки
lint: ## Запустить линтеры
	@echo "$(GREEN)Запуск линтеров...$(NC)"
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run ./...; \
	else \
		echo "$(RED)golangci-lint не установлен. Установите: https://golangci-lint.run/usage/install/$(NC)"; \
	fi

fmt: ## Форматировать код
	@echo "$(GREEN)Форматирование кода...$(NC)"
	go fmt ./...

vet: ## Запустить go vet
	@echo "$(GREEN)Запуск go vet...$(NC)"
	go vet ./...

# Установка зависимостей
deps: ## Установить зависимости
	@echo "$(GREEN)Установка зависимостей...$(NC)"
	go mod download
	go mod tidy

deps-update: ## Обновить зависимости
	@echo "$(GREEN)Обновление зависимостей...$(NC)"
	go get -u ./...
	go mod tidy

# CI/CD команды
ci-test: clean deps test-unit test-race lint ## Запустить все проверки для CI
	@echo "$(GREEN)Все проверки CI пройдены успешно!$(NC)"

# Информация о проекте
info: ## Показать информацию о проекте
	@echo "$(GREEN)Информация о проекте:$(NC)"
	@echo "Go версия: $$(go version)"
	@echo "Количество тестов: $$(find . -name '*_test.go' | wc -l | tr -d ' ')"
	@echo "Количество пакетов: $$(go list ./... | wc -l | tr -d ' ')"

# Генерация моков (для будущего использования)
generate-mocks: ## Генерировать моки
	@echo "$(GREEN)Генерация моков...$(NC)"
	@echo "$(YELLOW)TODO: Настроить mockgen или gomock$(NC)"
	# go generate ./...

.DEFAULT_GOAL := help

