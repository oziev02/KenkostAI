package domain

import "time"

// Message представляет входящее сообщение от 1С
type Message struct {
	ID          string            `json:"id"`
	UserInput   string            `json:"user_input"`
	UserID      string            `json:"user_id"`
	ChatID      string            `json:"chat_id"`
	ProjectID   string            `json:"project_id"`
	Metadata    map[string]string `json:"metadata"`
	ReceivedAt  time.Time         `json:"received_at"`
}

// Response представляет ответ для 1С
type Response struct {
	MessageID      string            `json:"message_id"`
	Text           string            `json:"text"`
	TechnicalCode  string            `json:"technical_code,omitempty"` // Код для создания заказа
	FunctionCalls  []FunctionCall    `json:"function_calls,omitempty"`
	Metadata       map[string]string `json:"metadata,omitempty"`
	RequiresAction bool              `json:"requires_action"` // Требуется ли действие от 1С
}

// FunctionCall представляет вызов функции GPT
type FunctionCall struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments"`
	Result    interface{}            `json:"result,omitempty"`
}

