# Подробная документация KenkostAI

## Содержание

1. [Обзор приложения](#обзор-приложения)
2. [Архитектура и структура проекта](#архитектура-и-структура-проекта)
3. [Запуск приложения (от начала до конца)](#запуск-приложения-от-начала-до-конца)
4. [Обработка запроса (полный поток)](#обработка-запроса-полный-поток)
5. [Хранение данных](#хранение-данных)
6. [Компоненты системы](#компоненты-системы)
7. [Взаимодействие с GPT](#взаимодействие-с-gpt)
8. [Функции GPT и их выполнение](#функции-gpt-и-их-выполнение)

---

## Обзор приложения

**KenkostAI** — это серверное приложение на Go, которое обрабатывает сообщения от клиентов через систему 1С и использует GPT-ассистента для помощи в поиске лекарств, формировании заказов и ответах на вопросы.

### Основной поток работы:

1. Клиент отправляет сообщение в WhatsApp
2. Gupshup получает сообщение и отправляет webhook в 1С
3. 1С передаёт сообщение на сервер KenkostAI
4. KenkostAI обрабатывает сообщение через GPT
5. GPT может вызывать функции для поиска товаров, работы с корзиной и т.д.
6. Ответ возвращается в 1С, который отправляет его клиенту

---

## Архитектура и структура проекта

Приложение использует **Clean Architecture (Hexagonal Architecture)** — это означает, что код разделён на слои с чёткой иерархией зависимостей.

### Структура директорий:

```
kenkostai/
├── cmd/server/main.go          # Точка входа в приложение
├── internal/
│   ├── domain/                 # Бизнес-сущности и интерфейсы
│   │   ├── message.go          # Модели сообщений и ответов
│   │   ├── product.go          # Модели товаров и аптек
│   │   ├── order.go            # Модели корзины и заказов
│   │   ├── gpt.go              # Модели для работы с GPT
│   │   └── repository.go       # Интерфейсы репозиториев
│   │
│   ├── usecase/                # Бизнес-логика
│   │   ├── message_handler.go  # Обработка сообщений и взаимодействие с GPT
│   │   └── technical_code.go   # Генерация технических кодов
│   │
│   ├── infrastructure/         # Внешние зависимости
│   │   ├── repository/postgres/ # Репозитории для PostgreSQL
│   │   │   ├── product_repo.go
│   │   │   ├── pharmacy_repo.go
│   │   │   ├── cart_repo.go
│   │   │   └── embedding_repo.go
│   │   ├── gpt/                # Клиент OpenAI GPT
│   │   │   └── client.go
│   │   └── logger/             # Логирование
│   │
│   ├── delivery/               # Точки входа
│   │   └── http/               # HTTP handlers
│   │       ├── handler.go      # HTTP обработчики
│   │       └── router.go       # Роутинг
│   │
│   └── config/                 # Конфигурация
│       └── config.go           # Загрузка конфигурации
```

### Слои архитектуры:

```
┌─────────────────────────────────────┐
│   Delivery Layer (HTTP Handlers)    │  ← Точка входа (HTTP запросы)
└──────────────┬──────────────────────┘
               │
┌──────────────▼──────────────────────┐
│   Use Case Layer (Business Logic)   │  ← Бизнес-логика
└──────────────┬──────────────────────┘
               │
┌──────────────▼──────────────────────┐
│   Domain Layer (Entities, Interfaces)│  ← Бизнес-сущности
└──────────────┬──────────────────────┘
               │
┌──────────────▼──────────────────────┐
│   Infrastructure (DB, GPT, Logger)  │  ← Внешние зависимости
└─────────────────────────────────────┘
```

**Принцип:** Зависимости направлены внутрь. Внешние слои зависят от внутренних, но не наоборот.

---

## Запуск приложения (от начала до конца)

### 1. Точка входа: `cmd/server/main.go`

Когда вы запускаете приложение командой `make run` или `go run cmd/server/main.go`, выполняется функция `main()`:

#### Шаг 1: Загрузка конфигурации
```go
cfg, err := config.Load()
```
- Читает переменные окружения из `.env` файла
- Создаёт структуру `Config` с настройками:
  - `Server` (хост, порт)
  - `Database` (подключение к PostgreSQL)
  - `OpenAI` (API ключ, URL, модель)
  - `Logger` (уровень логирования)

**Где хранится:** Переменные окружения (`.env` файл)

#### Шаг 2: Инициализация логгера
```go
log, err := logger.NewZapLogger(cfg.Logger.Level)
```
- Создаёт структурированный логгер на основе zap
- Используется для логирования всех операций

#### Шаг 3: Подключение к базе данных
```go
db, err := pgxpool.New(context.Background(), cfg.Database.DSN())
```
- Создаёт пул соединений к PostgreSQL
- Использует библиотеку `pgx/v5`
- **Где хранится:** PostgreSQL база данных

#### Шаг 4: Инициализация репозиториев
```go
productRepo := postgresRepo.NewProductRepository(db)
pharmacyRepo := postgresRepo.NewPharmacyRepository(db)
cartRepo := postgresRepo.NewCartRepository(db)
embeddingRepo := postgresRepo.NewEmbeddingRepository(db, cfg.OpenAI.APIKey, cfg.OpenAI.BaseURL)
```

**Репозитории** — это объекты, которые работают с базой данных:
- `ProductRepository` — поиск и получение товаров
- `PharmacyRepository` — поиск аптек
- `CartRepository` — работа с корзинами пользователей
- `EmbeddingRepository` — работа с векторными эмбеддингами для семантического поиска

**Где хранится:** Репозитории хранят ссылку на пул соединений БД

#### Шаг 5: Инициализация GPT клиента
```go
gptClient := gpt.NewOpenAIClient(cfg.OpenAI.APIKey, cfg.OpenAI.BaseURL, cfg.OpenAI.Model)
```
- Создаёт клиент для работы с OpenAI API
- Хранит API ключ и настройки

#### Шаг 6: Инициализация генератора технических кодов
```go
codeGen := usecase.NewTechnicalCodeGenerator()
```
- Генерирует уникальные коды для заказов (формат: `TC_<hex>`)

#### Шаг 7: Создание MessageHandler (бизнес-логика)
```go
messageHandler := usecase.NewMessageHandler(
    gptClient,
    productRepo,
    pharmacyRepo,
    cartRepo,
    embeddingRepo,
    log,
    codeGen,
)
```
- **MessageHandler** — это главный компонент, который обрабатывает сообщения
- Получает все зависимости через конструктор (Dependency Injection)

#### Шаг 8: Создание HTTP Handler
```go
handler := httpHandler.NewHandler(messageHandler, log)
```
- Создаёт HTTP обработчик, который принимает запросы от 1С
- Содержит ссылку на `MessageHandler`

#### Шаг 9: Настройка роутера
```go
router := httpHandler.Router(handler)
```
- Настраивает HTTP роуты:
  - `GET /health` — проверка здоровья сервиса
  - `POST /api/v1/message/process` — обработка сообщений

#### Шаг 10: Запуск HTTP сервера
```go
srv := &http.Server{
    Addr:         cfg.Server.Address(),
    Handler:      router,
    ReadTimeout:  15 * time.Second,
    WriteTimeout: 15 * time.Second,
    IdleTimeout:  60 * time.Second,
}
srv.ListenAndServe()
```
- Запускает HTTP сервер на указанном адресе (по умолчанию `:8080`)
- Сервер слушает входящие запросы

---

## Обработка запроса (полный поток)

Когда 1С отправляет POST запрос на `/api/v1/message/process`, происходит следующее:

### Шаг 1: HTTP Handler получает запрос

**Файл:** `internal/delivery/http/handler.go`

**Функция:** `Handler.ProcessMessage()`

```go
func (h *Handler) ProcessMessage(w http.ResponseWriter, r *http.Request)
```

**Что происходит:**
1. Проверяется метод запроса (должен быть POST)
2. Декодируется JSON тело запроса в структуру `ProcessMessageRequest`:
   ```go
   type ProcessMessageRequest struct {
       ID        string            // ID сообщения
       UserInput string            // Текст от пользователя
       UserID    string            // ID пользователя
       ChatID    string            // ID чата
       ProjectID string            // ID проекта
       Metadata  map[string]string // Дополнительные данные
   }
   ```
3. Выполняется валидация (проверяется, что `UserInput` и `UserID` не пустые)
4. Создаётся объект `domain.Message`:
   ```go
   msg := &domain.Message{
       ID:         req.ID,
       UserInput:  req.UserInput,
       UserID:     req.UserID,
       ChatID:     req.ChatID,
       ProjectID:  req.ProjectID,
       Metadata:   req.Metadata,
       ReceivedAt: time.Now(),
   }
   ```
5. Вызывается `messageHandler.Handle()` для обработки сообщения

**Где хранится:** В памяти как структура `domain.Message`

---

### Шаг 2: MessageHandler обрабатывает сообщение

**Файл:** `internal/usecase/message_handler.go`

**Функция:** `MessageHandler.Handle()`

```go
func (h *MessageHandler) Handle(ctx context.Context, msg *domain.Message) (*domain.Response, error)
```

**Что происходит:**

#### 2.1. Построение сообщений для GPT
```go
messages := h.buildMessages(msg)
```

**Функция:** `buildMessages()`

Создаёт массив сообщений для GPT:
1. **Системное сообщение** (роль: `system`):
   - Содержит инструкции для GPT-ассистента
   - Описывает задачи и доступные функции
   - Текст берётся из `getSystemPrompt()`

2. **Пользовательское сообщение** (роль: `user`):
   - Содержит текст `msg.UserInput` (то, что написал клиент)

**Где хранится:** В памяти как `[]domain.GPTMessage`

#### 2.2. Получение списка доступных функций
```go
functions := h.getAvailableFunctions()
```

**Функция:** `getAvailableFunctions()`

Возвращает список из 8 функций, которые GPT может вызывать:
1. `search_products` — поиск товаров по названию
2. `vector_search` — семантический поиск товаров
3. `get_product_info` — информация о товаре
4. `find_pharmacies` — поиск ближайших аптек
5. `add_to_cart` — добавление в корзину
6. `get_cart` — получение корзины
7. `clear_cart` — очистка корзины
8. `create_order` — создание заказа

Каждая функция имеет:
- `Name` — название
- `Description` — описание для GPT
- `Parameters` — схему параметров (JSON Schema)

**Где хранится:** В памяти как `[]domain.GPTFunction`

#### 2.3. Отправка запроса в GPT
```go
gptResp, err := h.gptClient.Chat(ctx, messages, functions)
```

**Файл:** `internal/infrastructure/gpt/client.go`

**Функция:** `OpenAIClient.Chat()`

**Что происходит:**
1. Создаётся структура `GPTRequest`:
   ```go
   reqBody := domain.GPTRequest{
       Model:       c.model,        // "gpt-4"
       Messages:    messages,       // Системное + пользовательское сообщение
       Temperature: 0.7,            // Креативность ответов
       Functions:   functions,      // Доступные функции
   }
   ```
2. Структура сериализуется в JSON
3. Отправляется HTTP POST запрос на `https://api.openai.com/v1/chat/completions`
4. В заголовках передаётся API ключ: `Authorization: Bearer <api_key>`
5. Получается ответ от OpenAI API
6. Ответ десериализуется в структуру `GPTResponse`

**Где хранится:** 
- Запрос отправляется через HTTP в OpenAI API
- Ответ хранится в памяти как `domain.GPTResponse`

**Структура ответа GPT:**
```go
type GPTResponse struct {
    ID      string
    Choices []struct {
        Message struct {
            Role         string
            Content      string              // Текст ответа
            FunctionCall *FunctionCallResponse // Если вызвана функция
        }
        FinishReason string
    }
    Usage struct {
        PromptTokens     int
        CompletionTokens int
        TotalTokens      int
    }
}
```

#### 2.4. Обработка ответа GPT
```go
response, err := h.processGPTResponse(ctx, msg, gptResp)
```

**Функция:** `processGPTResponse()`

**Что происходит:**

1. **Извлечение ответа:**
   ```go
   choice := gptResp.Choices[0]
   response := &domain.Response{
       MessageID: msg.ID,
       Text:      choice.Message.Content,  // Текст ответа GPT
   }
   ```

2. **Проверка вызова функции:**
   Если GPT решил вызвать функцию, в ответе будет `FunctionCall`:
   ```go
   if choice.Message.FunctionCall != nil {
       fc := choice.Message.FunctionCall
       // fc.Name — название функции (например, "search_products")
       // fc.Arguments — аргументы функции (map[string]interface{})
   }
   ```

3. **Выполнение функции:**
   ```go
   result, err := h.executeFunction(ctx, msg.UserID, fc.Name, fc.Arguments)
   ```
   Подробнее см. раздел [Функции GPT и их выполнение](#функции-gpt-и-их-выполнение)

4. **Повторный запрос к GPT (если функция была вызвана):**
   - Результат выполнения функции отправляется обратно в GPT
   - GPT получает результат и формирует финальный ответ пользователю
   - Это может происходить рекурсивно (GPT может вызвать несколько функций подряд)

5. **Проверка технического кода:**
   Если в ответе GPT есть строка `ORDER_READY:<order_id>`, это означает, что заказ готов:
   ```go
   if strings.HasPrefix(response.Text, "ORDER_READY:") {
       parts := strings.Split(response.Text, ":")
       orderID := parts[1]
       response.TechnicalCode = h.technicalCodeGen.Generate()  // Генерируется код типа "TC_abc123..."
       response.RequiresAction = true  // 1С должен обработать заказ
   }
   ```

**Где хранится:** В памяти как `domain.Response`

---

### Шаг 3: Возврат ответа в HTTP Handler

После обработки `MessageHandler` возвращает `domain.Response`:

```go
type Response struct {
    MessageID      string            // ID сообщения
    Text           string            // Текст ответа для пользователя
    TechnicalCode  string            // Технический код (если заказ готов)
    FunctionCalls   []FunctionCall    // Список вызванных функций
    Metadata       map[string]string  // Дополнительные данные
    RequiresAction bool              // Требуется ли действие от 1С
}
```

**HTTP Handler** преобразует это в JSON и отправляет ответ 1С:

```go
resp := ProcessMessageResponse{
    MessageID:      response.MessageID,
    Text:           response.Text,
    TechnicalCode:  response.TechnicalCode,
    FunctionCalls:  response.FunctionCalls,
    Metadata:       response.Metadata,
    RequiresAction: response.RequiresAction,
    Success:        true,
}
w.Header().Set("Content-Type", "application/json")
json.NewEncoder(w).Encode(resp)
```

**Где хранится:** Отправляется как HTTP ответ в формате JSON

---

## Хранение данных

### База данных PostgreSQL

Приложение использует PostgreSQL для хранения данных. Подключение настраивается через переменные окружения.

#### Таблицы:

1. **`products`** — товары
   ```sql
   CREATE TABLE products (
       id TEXT PRIMARY KEY,
       name TEXT NOT NULL,
       description TEXT,
       price DECIMAL(10,2),
       category TEXT,
       in_stock BOOLEAN,
       pharmacy_id TEXT
   );
   ```
   **Где используется:**
   - `ProductRepository.Search()` — поиск по названию
   - `ProductRepository.GetByID()` — получение по ID
   - `ProductRepository.VectorSearch()` — векторный поиск

2. **`product_embeddings`** — векторные представления товаров
   ```sql
   CREATE TABLE product_embeddings (
       product_id TEXT PRIMARY KEY,
       embedding vector(1536)  -- Вектор размерности 1536
   );
   ```
   **Где используется:**
   - `ProductRepository.VectorSearch()` — семантический поиск через pgvector
   - Векторы создаются через OpenAI Embeddings API

3. **`pharmacies`** — аптеки
   ```sql
   CREATE TABLE pharmacies (
       id TEXT PRIMARY KEY,
       name TEXT NOT NULL,
       address TEXT,
       lat DECIMAL(10,8),
       lon DECIMAL(11,8)
   );
   ```
   **Где используется:**
   - `PharmacyRepository.FindNearby()` — поиск ближайших аптек по координатам

4. **`carts`** — корзины пользователей
   ```sql
   CREATE TABLE carts (
       user_id TEXT PRIMARY KEY,
       items JSONB,              -- Массив товаров в формате JSON
       pharmacy_id TEXT,
       updated_at TIMESTAMP
   );
   ```
   **Где используется:**
   - `CartRepository.Get()` — получение корзины
   - `CartRepository.Save()` — сохранение корзины
   - `CartRepository.AddItem()` — добавление товара
   - `CartRepository.Clear()` — очистка корзины

   **Формат JSON в поле `items`:**
   ```json
   [
       {
           "product_id": "prod_123",
           "name": "Парацетамол",
           "quantity": 2,
           "price": 150.50
       }
   ]
   ```

### В памяти (во время выполнения)

1. **Конфигурация** (`config.Config`) — загружается при старте
2. **Пул соединений БД** (`pgxpool.Pool`) — создаётся при старте
3. **Репозитории** — создаются при старте, хранят ссылку на пул БД
4. **GPT клиент** — создаётся при старте, хранит API ключ
5. **MessageHandler** — создаётся при старте, хранит ссылки на все зависимости
6. **HTTP Handler** — создаётся при старте, хранит ссылку на MessageHandler
7. **Запросы/ответы** — создаются при каждом HTTP запросе, хранятся в памяти до отправки ответа

---

## Компоненты системы

### 1. Domain Layer (Бизнес-сущности)

**Назначение:** Определяет основные сущности и интерфейсы бизнес-логики.

#### Файлы:

- **`message.go`** — модели сообщений:
  - `Message` — входящее сообщение от 1С
  - `Response` — ответ для 1С
  - `FunctionCall` — вызов функции GPT

- **`product.go`** — модели товаров:
  - `Product` — товар (ID, название, описание, цена, категория, наличие)
  - `Pharmacy` — аптека (ID, название, адрес, координаты)
  - `SearchResult` — результат поиска

- **`order.go`** — модели заказов:
  - `OrderItem` — товар в корзине
  - `Cart` — корзина пользователя
  - `OrderRequest` — запрос на создание заказа

- **`gpt.go`** — модели для GPT:
  - `GPTMessage` — сообщение для GPT (role, content, name)
  - `GPTFunction` — описание функции для GPT
  - `GPTRequest` — запрос к GPT API
  - `GPTResponse` — ответ от GPT API
  - `FunctionCallResponse` — вызов функции в ответе GPT

- **`repository.go`** — интерфейсы репозиториев:
  - `ProductRepository` — работа с товарами
  - `PharmacyRepository` — работа с аптеками
  - `CartRepository` — работа с корзинами
  - `EmbeddingRepository` — работа с эмбеддингами

**Где используется:** Во всех слоях приложения (как контракты)

---

### 2. Use Case Layer (Бизнес-логика)

**Назначение:** Содержит сценарии использования и оркестрацию бизнес-логики.

#### Файлы:

- **`message_handler.go`** — главный обработчик сообщений:
  - `MessageHandler` — структура с зависимостями (GPT клиент, репозитории, логгер)
  - `Handle()` — главная функция обработки сообщения
  - `buildMessages()` — построение сообщений для GPT
  - `getSystemPrompt()` — системный промпт для GPT
  - `getAvailableFunctions()` — список доступных функций
  - `processGPTResponse()` — обработка ответа GPT
  - `executeFunction()` — выполнение функции, вызванной GPT
  - `formatFunctionResult()` — форматирование результата функции для GPT

- **`technical_code.go`** — генерация технических кодов:
  - `TechnicalCodeGenerator` — интерфейс
  - `technicalCodeGeneratorImpl` — реализация
  - `Generate()` — генерирует код формата `TC_<hex>`

**Где используется:** Вызывается из HTTP Handler

---

### 3. Infrastructure Layer (Внешние зависимости)

**Назначение:** Реализация работы с внешними системами (БД, GPT, логирование).

#### Репозитории (`internal/infrastructure/repository/postgres/`):

- **`product_repo.go`**:
  - `ProductRepository.Search()` — SQL запрос с `LIKE` для поиска по названию
  - `ProductRepository.GetByID()` — SQL запрос `SELECT ... WHERE id = $1`
  - `ProductRepository.VectorSearch()` — SQL запрос с `pgvector` для семантического поиска

- **`pharmacy_repo.go`**:
  - `PharmacyRepository.FindNearby()` — SQL запрос с вычислением расстояния по координатам

- **`cart_repo.go`**:
  - `CartRepository.Get()` — SQL запрос `SELECT ... WHERE user_id = $1`, десериализация JSONB
  - `CartRepository.Save()` — SQL запрос `INSERT ... ON CONFLICT ... DO UPDATE` (upsert)
  - `CartRepository.AddItem()` — получение корзины, добавление товара, сохранение
  - `CartRepository.Clear()` — SQL запрос `DELETE ... WHERE user_id = $1`

- **`embedding_repo.go`**:
  - `EmbeddingRepository.GetProductEmbedding()` — SQL запрос для получения вектора из БД
  - `EmbeddingRepository.CreateEmbedding()` — HTTP запрос к OpenAI Embeddings API

#### GPT клиент (`internal/infrastructure/gpt/client.go`):

- `OpenAIClient` — структура с API ключом и настройками
- `Chat()` — отправка HTTP POST запроса к OpenAI API `/chat/completions`

#### Логгер (`internal/infrastructure/logger/`):

- Структурированное логирование через zap
- Методы: `Info()`, `Error()`, `Fatal()`

**Где используется:** Вызывается из Use Case Layer

---

### 4. Delivery Layer (Точки входа)

**Назначение:** Приём HTTP запросов и возврат ответов.

#### Файлы:

- **`handler.go`**:
  - `Handler` — структура с `MessageHandler` и логгером
  - `ProcessMessage()` — обработка POST запроса `/api/v1/message/process`
  - `HealthCheck()` — обработка GET запроса `/health`

- **`router.go`**:
  - `Router()` — настройка HTTP роутов через библиотеку `chi`
  - Middleware: RequestID, RealIP, Logger, Recoverer, CORS

**Где используется:** Вызывается из `main.go` при запуске сервера

---

### 5. Config Layer (Конфигурация)

**Назначение:** Загрузка конфигурации из переменных окружения.

#### Файл:

- **`config.go`**:
  - `Config` — структура с настройками
  - `Load()` — чтение переменных окружения
  - `DSN()` — формирование строки подключения к БД
  - `Address()` — формирование адреса HTTP сервера

**Где используется:** Вызывается из `main.go` при старте

---

## Взаимодействие с GPT

### Как работает диалог с GPT:

1. **Первичный запрос:**
   - Системное сообщение (инструкции для GPT)
   - Пользовательское сообщение (текст от клиента)
   - Список доступных функций

2. **Ответ GPT:**
   - Может быть текстовый ответ
   - Может быть вызов функции (`FunctionCall`)

3. **Если вызвана функция:**
   - Функция выполняется в приложении
   - Результат отправляется обратно в GPT как сообщение с ролью `function`
   - GPT получает результат и формирует финальный ответ

4. **Рекурсивные вызовы:**
   - GPT может вызвать несколько функций подряд
   - После каждого вызова функции делается новый запрос к GPT
   - Процесс продолжается, пока GPT не вернёт финальный текстовый ответ

### Пример потока:

```
1. Пользователь: "Найди парацетамол"
   ↓
2. GPT решает вызвать функцию: search_products("парацетамол")
   ↓
3. Приложение выполняет функцию → находит товары в БД
   ↓
4. Результат отправляется в GPT: function message с результатами поиска
   ↓
5. GPT формирует ответ: "Нашёл несколько вариантов парацетамола: ..."
   ↓
6. Ответ отправляется пользователю
```

---

## Функции GPT и их выполнение

Когда GPT вызывает функцию, она обрабатывается в `MessageHandler.executeFunction()`.

### 1. `search_products`

**Параметры:**
- `query` (string) — поисковый запрос
- `limit` (int, опционально) — максимум результатов (по умолчанию 10)

**Что происходит:**
```go
products, err := h.productRepo.Search(ctx, query, limit)
```

**SQL запрос:**
```sql
SELECT id, name, description, price, category, in_stock, pharmacy_id
FROM products
WHERE LOWER(name) LIKE '%парацетамол%' OR LOWER(description) LIKE '%парацетамол%'
ORDER BY 
    CASE WHEN LOWER(name) LIKE 'парацетамол%' THEN 1 ELSE 2 END,
    name
LIMIT 10
```

**Где хранится:** Результаты возвращаются из таблицы `products` в БД

**Возвращает:** Массив `[]domain.Product`

---

### 2. `vector_search`

**Параметры:**
- `query` (string) — поисковый запрос
- `limit` (int, опционально) — максимум результатов

**Что происходит:**
1. Создаётся эмбеддинг для запроса:
   ```go
   embedding, err := h.embeddingRepo.CreateEmbedding(ctx, query)
   ```
   - Отправляется HTTP запрос к OpenAI Embeddings API
   - Получается вектор размерности 1536

2. Выполняется векторный поиск:
   ```go
   products, err := h.productRepo.VectorSearch(ctx, embedding, limit)
   ```

**SQL запрос:**
```sql
SELECT p.id, p.name, p.description, p.price, p.category, p.in_stock, p.pharmacy_id
FROM products p
JOIN product_embeddings pe ON p.id = pe.product_id
ORDER BY pe.embedding <-> $1::vector
LIMIT 10
```
Оператор `<->` — это оператор расстояния в pgvector (cosine distance).

**Где хранится:** 
- Эмбеддинги товаров — в таблице `product_embeddings` в БД
- Эмбеддинг запроса — создаётся на лету через API

**Возвращает:** Массив `[]domain.Product`

---

### 3. `get_product_info`

**Параметры:**
- `product_id` (string) — ID товара

**Что происходит:**
```go
product, err := h.productRepo.GetByID(ctx, productID)
```

**SQL запрос:**
```sql
SELECT id, name, description, price, category, in_stock, pharmacy_id
FROM products
WHERE id = $1
```

**Где хранится:** Результат возвращается из таблицы `products` в БД

**Возвращает:** `*domain.Product`

---

### 4. `find_pharmacies`

**Параметры:**
- `lat` (number) — широта
- `lon` (number) — долгота
- `radius_km` (number, опционально) — радиус поиска в км (по умолчанию 5)

**Что происходит:**
```go
pharmacies, err := h.pharmacyRepo.FindNearby(ctx, lat, lon, radiusKm)
```

**SQL запрос:** (примерный, использует формулу гаверсинуса для расстояния)
```sql
SELECT id, name, address, lat, lon,
       6371 * acos(
           cos(radians($1)) * cos(radians(lat)) *
           cos(radians(lon) - radians($2)) +
           sin(radians($1)) * sin(radians(lat))
       ) AS distance
FROM pharmacies
WHERE ... (расстояние <= radius_km)
ORDER BY distance
```

**Где хранится:** Результаты возвращаются из таблицы `pharmacies` в БД

**Возвращает:** Массив `[]domain.Pharmacy` с полем `Distance`

---

### 5. `add_to_cart`

**Параметры:**
- `product_id` (string) — ID товара
- `quantity` (int, опционально) — количество (по умолчанию 1)

**Что происходит:**
1. Получается товар по ID:
   ```go
   product, err := h.productRepo.GetByID(ctx, productID)
   ```

2. Создаётся `OrderItem`:
   ```go
   item := domain.OrderItem{
       ProductID: product.ID,
       Name:      product.Name,
       Quantity:  quantity,
       Price:     product.Price,
   }
   ```

3. Добавляется в корзину:
   ```go
   err = h.cartRepo.AddItem(ctx, userID, item)
   ```

**Что делает `AddItem()`:**
1. Получает корзину пользователя из БД
2. Проверяет, есть ли уже такой товар:
   - Если есть — увеличивает количество
   - Если нет — добавляет новый товар
3. Сохраняет корзину обратно в БД

**SQL запросы:**
```sql
-- Получение корзины
SELECT user_id, items, pharmacy_id
FROM carts
WHERE user_id = $1

-- Сохранение корзины (upsert)
INSERT INTO carts (user_id, items, pharmacy_id, updated_at)
VALUES ($1, $2, $3, NOW())
ON CONFLICT (user_id) 
DO UPDATE SET items = $2, pharmacy_id = $3, updated_at = NOW()
```

**Где хранится:** В таблице `carts` в БД, поле `items` (JSONB)

**Возвращает:** `{"status": "added", "product_id": "..."}`

---

### 6. `get_cart`

**Параметры:** Нет

**Что происходит:**
```go
cart, err := h.cartRepo.Get(ctx, userID)
```

**SQL запрос:**
```sql
SELECT user_id, items, pharmacy_id
FROM carts
WHERE user_id = $1
```

**Что делает `Get()`:**
1. Выполняет SQL запрос
2. Десериализует JSONB поле `items` в `[]domain.OrderItem`
3. Вычисляет итоговую сумму (`Total`) по всем товарам

**Где хранится:** Результат возвращается из таблицы `carts` в БД

**Возвращает:** `*domain.Cart` с полями:
- `UserID`
- `Items` — массив товаров
- `Total` — общая сумма
- `PharmacyID` — ID аптеки (если указана)

---

### 7. `clear_cart`

**Параметры:** Нет

**Что происходит:**
```go
err := h.cartRepo.Clear(ctx, userID)
```

**SQL запрос:**
```sql
DELETE FROM carts WHERE user_id = $1
```

**Где хранится:** Удаляется запись из таблицы `carts` в БД

**Возвращает:** `{"status": "cleared"}`

---

### 8. `create_order`

**Параметры:**
- `address` (string) — адрес доставки (обязательно)
- `payment_method` (string) — способ оплаты: "cash", "card", "online" (обязательно)
- `pharmacy_id` (string, опционально) — ID аптеки

**Что происходит:**

1. **Валидация:**
   ```go
   if address == "" {
       return nil, fmt.Errorf("address is required")
   }
   if paymentMethod == "" {
       return nil, fmt.Errorf("payment_method is required")
   }
   ```

2. **Получение корзины:**
   ```go
   cart, err := h.cartRepo.Get(ctx, userID)
   if len(cart.Items) == 0 {
       return nil, fmt.Errorf("cart is empty")
   }
   ```

3. **Генерация технического кода:**
   ```go
   techCode := h.technicalCodeGen.Generate()  // "TC_abc123..."
   orderID := fmt.Sprintf("order_%s", techCode)  // "order_TC_abc123..."
   ```

4. **Очистка корзины:**
   ```go
   _ = h.cartRepo.Clear(ctx, userID)
   ```

5. **Формирование результата:**
   ```go
   result := map[string]interface{}{
       "order_id":       orderID,
       "technical_code": techCode,
       "status":         "created",
       "message":        fmt.Sprintf("ORDER_READY:%s", orderID),
   }
   ```

**Где хранится:** 
- Заказ не сохраняется в БД (это делает 1С)
- Технический код генерируется случайно (16 байт в hex)

**Возвращает:** Результат с `message: "ORDER_READY:<order_id>"`

**Что происходит дальше:**
- GPT получает результат и видит `message: "ORDER_READY:<order_id>"`
- GPT включает это в свой ответ пользователю
- В `processGPTResponse()` проверяется, есть ли в ответе `ORDER_READY:`
- Если есть — генерируется технический код и устанавливается `RequiresAction = true`
- 1С получает ответ с техническим кодом и создаёт документы заказа

---

## Резюме: Полный поток данных

### Пример: Пользователь ищет товар и создаёт заказ

1. **Клиент → WhatsApp → Gupshup → 1С → KenkostAI**
   - Запрос: `POST /api/v1/message/process`
   - Body: `{"user_input": "Найди парацетамол", "user_id": "user_123", ...}`

2. **HTTP Handler** (`handler.go`)
   - Декодирует JSON
   - Создаёт `domain.Message`
   - Вызывает `messageHandler.Handle()`

3. **MessageHandler** (`message_handler.go`)
   - Строит сообщения для GPT
   - Отправляет запрос в GPT через `gptClient.Chat()`

4. **GPT Client** (`gpt/client.go`)
   - HTTP POST к OpenAI API
   - Получает ответ: GPT вызвал функцию `search_products("парацетамол")`

5. **MessageHandler.executeFunction()**
   - Вызывает `productRepo.Search()`
   - SQL запрос к таблице `products`
   - Возвращает массив товаров

6. **MessageHandler.processGPTResponse()**
   - Отправляет результат функции обратно в GPT
   - GPT формирует ответ: "Нашёл несколько вариантов..."

7. **Пользователь добавляет товар в корзину:**
   - Новый запрос: `{"user_input": "Добавь первый товар в корзину"}`
   - GPT вызывает `add_to_cart(product_id="prod_1")`
   - `cartRepo.AddItem()` сохраняет в таблицу `carts` (JSONB)

8. **Пользователь создаёт заказ:**
   - Новый запрос: `{"user_input": "Оформи заказ на адрес ул. Ленина 1, оплата картой"}`
   - GPT вызывает `create_order(address="ул. Ленина 1", payment_method="card")`
   - Генерируется технический код `TC_abc123...`
   - Корзина очищается
   - GPT получает `message: "ORDER_READY:order_TC_abc123..."`
   - GPT включает это в ответ

9. **Обработка технического кода:**
   - `processGPTResponse()` обнаруживает `ORDER_READY:`
   - Генерируется технический код
   - `RequiresAction = true`

10. **Ответ → 1С → Gupshup → WhatsApp → Клиент**
    - HTTP ответ: `{"text": "...", "technical_code": "TC_abc123...", "requires_action": true}`
    - 1С обрабатывает технический код и создаёт документы заказа

---

## Полезные команды

- `make run` — запуск приложения
- `make migrate-up` — применение миграций БД
- `make fmt` — форматирование кода
- `make lint` — проверка кода линтером
- `make test` — запуск тестов

---

## Заключение

Это приложение представляет собой серверную часть системы обработки сообщений с использованием GPT. Оно следует принципам Clean Architecture, что делает код модульным, тестируемым и расширяемым.

Основные компоненты:
- **HTTP Handler** — приём запросов
- **MessageHandler** — бизнес-логика и взаимодействие с GPT
- **Репозитории** — работа с БД
- **GPT Client** — взаимодействие с OpenAI API

Все данные хранятся в PostgreSQL, а взаимодействие с GPT происходит через HTTP API.
