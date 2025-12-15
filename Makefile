.PHONY: build run test clean docker-build docker-up docker-down migrate-up migrate-down

# Переменные
BINARY_NAME=kenkostai
DOCKER_COMPOSE=docker-compose

# Сборка приложения
build:
	go build -o bin/$(BINARY_NAME) ./cmd/server

# Запуск приложения
run:
	go run ./cmd/server

# Тесты
test:
	go test -v ./...

# Очистка
clean:
	rm -rf bin/
	go clean

# Docker сборка
docker-build:
	$(DOCKER_COMPOSE) build

# Docker запуск
docker-up:
	$(DOCKER_COMPOSE) up -d

# Docker остановка
docker-down:
	$(DOCKER_COMPOSE) down

# Docker логи
docker-logs:
	$(DOCKER_COMPOSE) logs -f

# Миграции вверх
migrate-up:
	@echo "Запуск миграций..."
	@docker exec -i kenkostai_postgres psql -U postgres -d kenkostai < migrations/001_init_schema.up.sql
	@docker exec -i kenkostai_postgres psql -U postgres -d kenkostai < migrations/002_sample_data.up.sql

# Миграции вниз
migrate-down:
	@echo "Откат миграций..."
	@docker exec -i kenkostai_postgres psql -U postgres -d kenkostai < migrations/002_sample_data.down.sql
	@docker exec -i kenkostai_postgres psql -U postgres -d kenkostai < migrations/001_init_schema.down.sql

# Установка зависимостей
deps:
	go mod download
	go mod tidy

# Форматирование кода
fmt:
	go fmt ./...

# Линтинг
lint:
	golangci-lint run

# Полный запуск (сборка + запуск в Docker)
start: docker-build docker-up
	@echo "Ожидание готовности БД..."
	@sleep 5
	@make migrate-up
	@echo "Сервис запущен на http://localhost:8080"

