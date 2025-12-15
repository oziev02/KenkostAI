# KenkostAI

Коммерческий проект на Golang для обработки сообщений WhatsApp через 1С и GPT-ассистента.

## Архитектура

Проект использует Clean Architecture (Hexagonal Architecture), принятую в российском Bigtech:

```
internal/
├── domain/          # Бизнес-логика и сущности
├── usecase/         # Сценарии использования
├── infrastructure/  # Внешние зависимости (БД, GPT, логирование)
│   ├── repository/  # Репозитории для работы с БД
│   ├── gpt/         # Клиент OpenAI GPT
│   └── logger/      # Логирование
├── delivery/        # Точки входа (HTTP)
└── config/          # Конфигурация
```

## Поток обработки сообщений

1. Клиент отправляет сообщение в WhatsApp
2. Gupshup получает сообщение и отправляет webhook в 1С
3. 1С принимает сообщение, фиксирует в журнале и передаёт на сервер KenkostAI
4. Сервер KenkostAI принимает запрос от 1С и передаёт текст в GPT-ассистента
5. GPT анализирует сообщение и может:
   - выдать ответ
   - вызвать функцию поиска товаров
   - инициировать векторный поиск
   - собрать корзину
   - запросить недостающие данные
6. KenkostAI обрабатывает вызовы функций — обращается к PostgreSQL, делает векторный поиск
7. Ответ GPT возвращается на сервер KenkostAI, затем передаётся в 1С
8. 1С отправляет ответ клиенту через Gupshup
9. Когда GPT завершает заказ, он отправляет технический код
10. 1С ловит технический код, создаёт документы, оформляет заказ

## Требования

- Go 1.21+
- PostgreSQL 16+ с расширением pgvector
- Docker и Docker Compose (для запуска через Docker)
- OpenAI API ключ

## Установка и запуск

### Локальная разработка

1. Клонируйте репозиторий:
```bash
git clone <repository-url>
cd kenkostai
```

2. Установите зависимости:
```bash
make deps
```

3. Настройте переменные окружения:
```bash
cp .env.example .env
# Отредактируйте .env и укажите ваш OPENAI_API_KEY
```

4. Запустите PostgreSQL с pgvector:
```bash
docker run -d \
  --name kenkostai_postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=kenkostai \
  -p 5432:5432 \
  pgvector/pgvector:pg16
```

5. Примените миграции:
```bash
make migrate-up
```

6. Запустите приложение:
```bash
make run
```

### Docker Compose

1. Настройте переменные окружения:
```bash
cp .env.example .env
# Отредактируйте .env и укажите ваш OPENAI_API_KEY
```

2. Запустите все сервисы:
```bash
make start
```

Или вручную:
```bash
docker-compose up -d
make migrate-up
```

## API

### Обработка сообщения

**POST** `/api/v1/message/process`

Запрос:
```json
{
  "id": "msg_123",
  "user_input": "Найди парацетамол",
  "user_id": "user_456",
  "chat_id": "chat_789",
  "project_id": "project_1",
  "metadata": {
    "source": "whatsapp"
  }
}
```

Ответ:
```json
{
  "message_id": "msg_123",
  "text": "Нашёл несколько вариантов парацетамола...",
  "technical_code": "",
  "function_calls": [],
  "metadata": {},
  "requires_action": false,
  "success": true
}
```

### Health Check

**GET** `/health`

Ответ:
```json
{
  "status": "ok"
}
```

## Доступные функции GPT

- `search_products` - поиск товаров по названию
- `vector_search` - семантический поиск товаров
- `get_product_info` - получение информации о товаре
- `find_pharmacies` - поиск ближайших аптек
- `add_to_cart` - добавление товара в корзину
- `get_cart` - получение содержимого корзины
- `clear_cart` - очистка корзины
- `create_order` - создание заказа (возвращает технический код)

## Технический код заказа

Когда GPT завершает формирование заказа, он возвращает технический код в формате `ORDER_READY:<order_id>`. 1С должен обработать этот код и создать документы заказа.

## Структура БД

- `products` - товары
- `product_embeddings` - векторные представления товаров для семантического поиска
- `pharmacies` - аптеки
- `carts` - корзины пользователей

## Разработка

### Форматирование кода
```bash
make fmt
```

### Линтинг
```bash
make lint
```

### Тесты
```bash
make test
```

## Лицензия

Proprietary

