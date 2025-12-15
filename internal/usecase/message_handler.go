package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/oziev02/kenkostai/internal/domain"
	"github.com/oziev02/kenkostai/internal/infrastructure/gpt"
	"github.com/oziev02/kenkostai/internal/infrastructure/logger"
)

// MessageHandler обрабатывает входящие сообщения
type MessageHandler struct {
	gptClient        gpt.Client
	productRepo      domain.ProductRepository
	pharmacyRepo     domain.PharmacyRepository
	cartRepo         domain.CartRepository
	embeddingRepo    domain.EmbeddingRepository
	logger           logger.Logger
	technicalCodeGen TechnicalCodeGenerator
}

// NewMessageHandler создает новый обработчик сообщений
func NewMessageHandler(
	gptClient gpt.Client,
	productRepo domain.ProductRepository,
	pharmacyRepo domain.PharmacyRepository,
	cartRepo domain.CartRepository,
	embeddingRepo domain.EmbeddingRepository,
	logger logger.Logger,
	codeGen TechnicalCodeGenerator,
) *MessageHandler {
	return &MessageHandler{
		gptClient:        gptClient,
		productRepo:      productRepo,
		pharmacyRepo:     pharmacyRepo,
		cartRepo:         cartRepo,
		embeddingRepo:    embeddingRepo,
		logger:           logger,
		technicalCodeGen: codeGen,
	}
}

// Handle обрабатывает входящее сообщение
func (h *MessageHandler) Handle(ctx context.Context, msg *domain.Message) (*domain.Response, error) {
	h.logger.Info("Processing message", "message_id", msg.ID, "user_id", msg.UserID)

	// Получаем историю сообщений (можно расширить для хранения контекста)
	messages := h.buildMessages(msg)

	// Получаем доступные функции
	functions := h.getAvailableFunctions()

	// Отправляем запрос в GPT
	gptResp, err := h.gptClient.Chat(ctx, messages, functions)
	if err != nil {
		h.logger.Error("GPT request failed", "error", err)
		return nil, fmt.Errorf("gpt request failed: %w", err)
	}

	// Обрабатываем ответ GPT
	response, err := h.processGPTResponse(ctx, msg, gptResp)
	if err != nil {
		h.logger.Error("Failed to process GPT response", "error", err)
		return nil, fmt.Errorf("process gpt response: %w", err)
	}

	return response, nil
}

// buildMessages строит список сообщений для GPT
func (h *MessageHandler) buildMessages(msg *domain.Message) []domain.GPTMessage {
	systemMsg := domain.GPTMessage{
		Role:    "system",
		Content: h.getSystemPrompt(),
	}

	userMsg := domain.GPTMessage{
		Role:    "user",
		Content: msg.UserInput,
	}

	return []domain.GPTMessage{systemMsg, userMsg}
}

// getSystemPrompt возвращает системный промпт для GPT
func (h *MessageHandler) getSystemPrompt() string {
	return `Ты - ассистент аптеки KenkostAI. Твоя задача:
1. Помогать клиентам найти нужные лекарства и товары
2. Отвечать на вопросы о товарах
3. Помогать формировать заказы
4. Запрашивать недостающие данные (адрес, способ оплаты)

Когда заказ готов к оформлению, отправь технический код в формате: ORDER_READY:<order_id>

Доступные функции:
- search_products: поиск товаров по названию
- vector_search: семантический поиск товаров
- get_product_info: получение информации о товаре
- find_pharmacies: поиск ближайших аптек
- add_to_cart: добавление товара в корзину
- get_cart: получение содержимого корзины
- clear_cart: очистка корзины
- create_order: создание заказа (требует адрес и способ оплаты)`
}

// getAvailableFunctions возвращает список доступных функций для GPT
func (h *MessageHandler) getAvailableFunctions() []domain.GPTFunction {
	return []domain.GPTFunction{
		{
			Name:        "search_products",
			Description: "Поиск товаров по названию или описанию",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"query": map[string]interface{}{
						"type":        "string",
						"description": "Поисковый запрос",
					},
					"limit": map[string]interface{}{
						"type":        "integer",
						"description": "Максимальное количество результатов",
						"default":     10,
					},
				},
				"required": []string{"query"},
			},
		},
		{
			Name:        "vector_search",
			Description: "Семантический поиск товаров с использованием векторного поиска",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"query": map[string]interface{}{
						"type":        "string",
						"description": "Поисковый запрос для семантического поиска",
					},
					"limit": map[string]interface{}{
						"type":        "integer",
						"description": "Максимальное количество результатов",
						"default":     10,
					},
				},
				"required": []string{"query"},
			},
		},
		{
			Name:        "get_product_info",
			Description: "Получение подробной информации о товаре по ID",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"product_id": map[string]interface{}{
						"type":        "string",
						"description": "ID товара",
					},
				},
				"required": []string{"product_id"},
			},
		},
		{
			Name:        "find_pharmacies",
			Description: "Поиск ближайших аптек по координатам",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"lat": map[string]interface{}{
						"type":        "number",
						"description": "Широта",
					},
					"lon": map[string]interface{}{
						"type":        "number",
						"description": "Долгота",
					},
					"radius_km": map[string]interface{}{
						"type":        "number",
						"description": "Радиус поиска в километрах",
						"default":     5.0,
					},
				},
				"required": []string{"lat", "lon"},
			},
		},
		{
			Name:        "add_to_cart",
			Description: "Добавление товара в корзину",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"product_id": map[string]interface{}{
						"type":        "string",
						"description": "ID товара",
					},
					"quantity": map[string]interface{}{
						"type":        "integer",
						"description": "Количество",
						"default":     1,
					},
				},
				"required": []string{"product_id"},
			},
		},
		{
			Name:        "get_cart",
			Description: "Получение содержимого корзины",
			Parameters:  map[string]interface{}{"type": "object", "properties": map[string]interface{}{}},
		},
		{
			Name:        "clear_cart",
			Description: "Очистка корзины",
			Parameters:  map[string]interface{}{"type": "object", "properties": map[string]interface{}{}},
		},
		{
			Name:        "create_order",
			Description: "Создание заказа. Требует адрес и способ оплаты. После успешного создания возвращает технический код.",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"address": map[string]interface{}{
						"type":        "string",
						"description": "Адрес доставки",
					},
					"payment_method": map[string]interface{}{
						"type":        "string",
						"description": "Способ оплаты (cash, card, online)",
					},
					"pharmacy_id": map[string]interface{}{
						"type":        "string",
						"description": "ID аптеки (опционально)",
					},
				},
				"required": []string{"address", "payment_method"},
			},
		},
	}
}

// processGPTResponse обрабатывает ответ от GPT
func (h *MessageHandler) processGPTResponse(ctx context.Context, msg *domain.Message, gptResp *domain.GPTResponse) (*domain.Response, error) {
	if len(gptResp.Choices) == 0 {
		return nil, fmt.Errorf("empty gpt response")
	}

	choice := gptResp.Choices[0]
	response := &domain.Response{
		MessageID:     msg.ID,
		Text:          choice.Message.Content,
		FunctionCalls: []domain.FunctionCall{},
		Metadata:      make(map[string]string),
	}

	// Если GPT вызвал функцию
	if choice.Message.FunctionCall != nil {
		fc := choice.Message.FunctionCall
		h.logger.Info("GPT called function", "function", fc.Name)

		// Выполняем функцию
		result, err := h.executeFunction(ctx, msg.UserID, fc.Name, fc.Arguments)
		if err != nil {
			h.logger.Error("Function execution failed", "function", fc.Name, "error", err)
			response.Text = fmt.Sprintf("Ошибка при выполнении функции: %v", err)
			return response, nil
		}

		// Сохраняем результат вызова функции
		functionCall := domain.FunctionCall{
			Name:      fc.Name,
			Arguments: fc.Arguments,
			Result:    result,
		}
		response.FunctionCalls = append(response.FunctionCalls, functionCall)

		// Если функция вернула результат, отправляем его обратно в GPT
		if result != nil {
			functionMsg := domain.GPTMessage{
				Role:    "function",
				Name:    fc.Name,
				Content: h.formatFunctionResult(fc.Name, result),
			}

			// Делаем второй запрос к GPT с результатом функции
			messages := h.buildMessages(msg)
			messages = append(messages, domain.GPTMessage{
				Role:    "assistant",
				Content: "",
			})
			messages = append(messages, functionMsg)

			finalResp, err := h.gptClient.Chat(ctx, messages, h.getAvailableFunctions())
			if err != nil {
				h.logger.Error("Second GPT request failed", "error", err)
				// Возвращаем результат функции напрямую
				response.Text = h.formatFunctionResult(fc.Name, result)
				return response, nil
			}

			if len(finalResp.Choices) > 0 {
				response.Text = finalResp.Choices[0].Message.Content

				// Проверяем, не вызвал ли GPT еще одну функцию
				if finalResp.Choices[0].Message.FunctionCall != nil {
					// Рекурсивно обрабатываем (можно ограничить глубину)
					return h.processGPTResponse(ctx, msg, finalResp)
				}
			}
		}
	}

	// Проверяем, содержит ли ответ технический код
	if strings.HasPrefix(response.Text, "ORDER_READY:") {
		parts := strings.Split(response.Text, ":")
		if len(parts) >= 2 {
			orderID := strings.TrimSpace(parts[1])
			response.TechnicalCode = h.technicalCodeGen.Generate()
			response.RequiresAction = true
			response.Metadata["order_id"] = orderID
			h.logger.Info("Order ready", "order_id", orderID, "technical_code", response.TechnicalCode)
		}
	}

	return response, nil
}

// executeFunction выполняет функцию, вызванную GPT
func (h *MessageHandler) executeFunction(ctx context.Context, userID string, name string, args map[string]interface{}) (interface{}, error) {
	switch name {
	case "search_products":
		query, _ := args["query"].(string)
		limit := 10
		if l, ok := args["limit"].(float64); ok {
			limit = int(l)
		}
		products, err := h.productRepo.Search(ctx, query, limit)
		if err != nil {
			return nil, err
		}
		return products, nil

	case "vector_search":
		query, _ := args["query"].(string)
		limit := 10
		if l, ok := args["limit"].(float64); ok {
			limit = int(l)
		}
		// Создаем эмбеддинг для запроса
		embedding, err := h.embeddingRepo.CreateEmbedding(ctx, query)
		if err != nil {
			return nil, fmt.Errorf("create embedding: %w", err)
		}
		products, err := h.productRepo.VectorSearch(ctx, embedding, limit)
		if err != nil {
			return nil, err
		}
		return products, nil

	case "get_product_info":
		productID, _ := args["product_id"].(string)
		product, err := h.productRepo.GetByID(ctx, productID)
		if err != nil {
			return nil, err
		}
		return product, nil

	case "find_pharmacies":
		lat, _ := args["lat"].(float64)
		lon, _ := args["lon"].(float64)
		radiusKm := 5.0
		if r, ok := args["radius_km"].(float64); ok {
			radiusKm = r
		}
		pharmacies, err := h.pharmacyRepo.FindNearby(ctx, lat, lon, radiusKm)
		if err != nil {
			return nil, err
		}
		return pharmacies, nil

	case "add_to_cart":
		productID, _ := args["product_id"].(string)
		quantity := 1
		if q, ok := args["quantity"].(float64); ok {
			quantity = int(q)
		}
		product, err := h.productRepo.GetByID(ctx, productID)
		if err != nil {
			return nil, fmt.Errorf("product not found: %w", err)
		}
		item := domain.OrderItem{
			ProductID: product.ID,
			Name:      product.Name,
			Quantity:  quantity,
			Price:     product.Price,
		}
		err = h.cartRepo.AddItem(ctx, userID, item)
		if err != nil {
			return nil, err
		}
		return map[string]string{"status": "added", "product_id": productID}, nil

	case "get_cart":
		cart, err := h.cartRepo.Get(ctx, userID)
		if err != nil {
			return nil, err
		}
		return cart, nil

	case "clear_cart":
		err := h.cartRepo.Clear(ctx, userID)
		if err != nil {
			return nil, err
		}
		return map[string]string{"status": "cleared"}, nil

	case "create_order":
		address, _ := args["address"].(string)
		paymentMethod, _ := args["payment_method"].(string)
		pharmacyID, _ := args["pharmacy_id"].(string)

		cart, err := h.cartRepo.Get(ctx, userID)
		if err != nil {
			return nil, fmt.Errorf("get cart: %w", err)
		}
		if len(cart.Items) == 0 {
			return nil, fmt.Errorf("cart is empty")
		}

		// Валидация данных заказа
		if address == "" {
			return nil, fmt.Errorf("address is required")
		}
		if paymentMethod == "" {
			return nil, fmt.Errorf("payment_method is required")
		}

		// Генерируем технический код
		techCode := h.technicalCodeGen.Generate()
		orderID := fmt.Sprintf("order_%s", techCode)

		// Очищаем корзину
		_ = h.cartRepo.Clear(ctx, userID)

		result := map[string]interface{}{
			"order_id":       orderID,
			"technical_code": techCode,
			"status":         "created",
			"message":        fmt.Sprintf("ORDER_READY:%s", orderID),
		}
		
		// Добавляем pharmacy_id если указан
		if pharmacyID != "" {
			result["pharmacy_id"] = pharmacyID
		}

		h.logger.Info("Order created", "order_id", orderID, "user_id", userID, "pharmacy_id", pharmacyID)
		
		return result, nil

	default:
		return nil, fmt.Errorf("unknown function: %s", name)
	}
}

// formatFunctionResult форматирует результат функции для GPT
func (h *MessageHandler) formatFunctionResult(functionName string, result interface{}) string {
	data, err := json.Marshal(result)
	if err != nil {
		return fmt.Sprintf("Error formatting result: %v", err)
	}
	return string(data)
}

