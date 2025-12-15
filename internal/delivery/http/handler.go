package http

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/oziev02/kenkostai/internal/domain"
	"github.com/oziev02/kenkostai/internal/infrastructure/logger"
	"github.com/oziev02/kenkostai/internal/usecase"
)

// Handler HTTP обработчик
type Handler struct {
	messageHandler *usecase.MessageHandler
	logger         logger.Logger
}

// NewHandler создает новый HTTP обработчик
func NewHandler(messageHandler *usecase.MessageHandler, logger logger.Logger) *Handler {
	return &Handler{
		messageHandler: messageHandler,
		logger:         logger,
	}
}

// ProcessMessageRequest запрос на обработку сообщения от 1С
type ProcessMessageRequest struct {
	ID        string            `json:"id"`
	UserInput string            `json:"user_input"`
	UserID    string            `json:"user_id"`
	ChatID    string            `json:"chat_id"`
	ProjectID string            `json:"project_id"`
	Metadata  map[string]string `json:"metadata,omitempty"`
}

// ProcessMessageResponse ответ на обработку сообщения
type ProcessMessageResponse struct {
	MessageID     string            `json:"message_id"`
	Text          string            `json:"text"`
	TechnicalCode string            `json:"technical_code,omitempty"`
	FunctionCalls []domain.FunctionCall `json:"function_calls,omitempty"`
	Metadata      map[string]string `json:"metadata,omitempty"`
	RequiresAction bool             `json:"requires_action"`
	Success       bool              `json:"success"`
	Error         string            `json:"error,omitempty"`
}

// ProcessMessage обрабатывает входящее сообщение от 1С
func (h *Handler) ProcessMessage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ProcessMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("Failed to decode request", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Валидация
	if req.UserInput == "" || req.UserID == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	// Преобразуем в domain.Message
	msg := &domain.Message{
		ID:         req.ID,
		UserInput:  req.UserInput,
		UserID:     req.UserID,
		ChatID:     req.ChatID,
		ProjectID:  req.ProjectID,
		Metadata:   req.Metadata,
		ReceivedAt: time.Now(),
	}

	// Обрабатываем сообщение
	response, err := h.messageHandler.Handle(r.Context(), msg)
	if err != nil {
		h.logger.Error("Failed to process message", "error", err, "message_id", msg.ID)
		resp := ProcessMessageResponse{
			MessageID: msg.ID,
			Success:   false,
			Error:     err.Error(),
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(resp)
		return
	}

	// Формируем ответ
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
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		h.logger.Error("Failed to encode response", "error", err)
	}
}

// HealthCheck проверка здоровья сервиса
func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

