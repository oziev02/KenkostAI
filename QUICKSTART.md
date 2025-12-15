# Быстрый старт

## Предварительные требования

- Docker и Docker Compose
- OpenAI API ключ

## Запуск за 3 шага

### 1. Настройте переменные окружения

```bash
cp .env.example .env
# Отредактируйте .env и укажите ваш OPENAI_API_KEY
```

### 2. Запустите сервисы

```bash
make start
```

Или вручную:
```bash
docker-compose up -d
# Подождите 5-10 секунд для запуска БД
make migrate-up
```

### 3. Проверьте работу

```bash
curl http://localhost:8080/health
```

Должен вернуться: `{"status":"ok"}`

## Тестирование API

Используйте примеры из `examples/api_example.sh`:

```bash
./examples/api_example.sh
```

Или вручную:

```bash
curl -X POST http://localhost:8080/api/v1/message/process \
  -H "Content-Type: application/json" \
  -d '{
    "id": "msg_001",
    "user_input": "Найди парацетамол",
    "user_id": "user_123",
    "chat_id": "chat_456",
    "project_id": "project_1"
  }'
```

## Остановка

```bash
make docker-down
```

Или:

```bash
docker-compose down
```

## Локальная разработка (без Docker)

### 1. Установите PostgreSQL с pgvector

```bash
docker run -d \
  --name kenkostai_postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=kenkostai \
  -p 5432:5432 \
  pgvector/pgvector:pg16
```

### 2. Примените миграции

```bash
psql -h localhost -U postgres -d kenkostai < migrations/001_init_schema.up.sql
psql -h localhost -U postgres -d kenkostai < migrations/002_sample_data.up.sql
```

### 3. Настройте .env

```bash
cp .env.example .env
# Укажите OPENAI_API_KEY
```

### 4. Запустите приложение

```bash
make run
```

## Полезные команды

```bash
# Просмотр логов
make docker-logs

# Пересборка
make docker-build

# Остановка и очистка
docker-compose down -v
```

## Структура ответа API

Успешный ответ:
```json
{
  "message_id": "msg_001",
  "text": "Нашёл несколько вариантов...",
  "technical_code": "",
  "function_calls": [],
  "metadata": {},
  "requires_action": false,
  "success": true
}
```

Ответ с техническим кодом (заказ готов):
```json
{
  "message_id": "msg_004",
  "text": "Заказ оформлен! Номер заказа: order_TC_...",
  "technical_code": "TC_abc123...",
  "function_calls": [...],
  "metadata": {
    "order_id": "order_TC_abc123..."
  },
  "requires_action": true,
  "success": true
}
```

## Интеграция с 1С

1. 1С отправляет POST запрос на `/api/v1/message/process`
2. KenkostAI обрабатывает через GPT
3. Возвращает ответ с `text` и опционально `technical_code`
4. Если `requires_action: true` и есть `technical_code`, 1С создаёт заказ
5. 1С отправляет ответ клиенту через Gupshup

