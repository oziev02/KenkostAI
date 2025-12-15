#!/bin/bash

# Примеры использования API KenkostAI

BASE_URL="http://localhost:8080"

echo "=== Health Check ==="
curl -X GET "${BASE_URL}/health"
echo -e "\n\n"

echo "=== Поиск товаров ==="
curl -X POST "${BASE_URL}/api/v1/message/process" \
  -H "Content-Type: application/json" \
  -d '{
    "id": "msg_001",
    "user_input": "Найди парацетамол",
    "user_id": "user_123",
    "chat_id": "chat_456",
    "project_id": "project_1"
  }'
echo -e "\n\n"

echo "=== Добавление в корзину ==="
curl -X POST "${BASE_URL}/api/v1/message/process" \
  -H "Content-Type: application/json" \
  -d '{
    "id": "msg_002",
    "user_input": "Добавь парацетамол 500мг в корзину",
    "user_id": "user_123",
    "chat_id": "chat_456",
    "project_id": "project_1"
  }'
echo -e "\n\n"

echo "=== Просмотр корзины ==="
curl -X POST "${BASE_URL}/api/v1/message/process" \
  -H "Content-Type: application/json" \
  -d '{
    "id": "msg_003",
    "user_input": "Покажи мою корзину",
    "user_id": "user_123",
    "chat_id": "chat_456",
    "project_id": "project_1"
  }'
echo -e "\n\n"

echo "=== Создание заказа ==="
curl -X POST "${BASE_URL}/api/v1/message/process" \
  -H "Content-Type: application/json" \
  -d '{
    "id": "msg_004",
    "user_input": "Оформи заказ на адрес: Москва, ул. Ленина, д. 10, кв. 5. Способ оплаты: карта",
    "user_id": "user_123",
    "chat_id": "chat_456",
    "project_id": "project_1"
  }'
echo -e "\n\n"

