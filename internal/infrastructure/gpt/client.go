package gpt

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/oziev02/kenkostai/internal/domain"
)

// Client интерфейс для работы с GPT
type Client interface {
	Chat(ctx context.Context, messages []domain.GPTMessage, functions []domain.GPTFunction) (*domain.GPTResponse, error)
}

// OpenAIClient реализация клиента OpenAI
type OpenAIClient struct {
	apiKey     string
	baseURL    string
	model      string
	httpClient *http.Client
}

// NewOpenAIClient создает новый клиент OpenAI
func NewOpenAIClient(apiKey, baseURL, model string) *OpenAIClient {
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	if model == "" {
		model = "gpt-4"
	}

	return &OpenAIClient{
		apiKey: apiKey,
		baseURL: baseURL,
		model:   model,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

// Chat отправляет запрос в GPT
func (c *OpenAIClient) Chat(ctx context.Context, messages []domain.GPTMessage, functions []domain.GPTFunction) (*domain.GPTResponse, error) {
	reqBody := domain.GPTRequest{
		Model:       c.model,
		Messages:    messages,
		Temperature: 0.7,
	}

	if len(functions) > 0 {
		reqBody.Functions = functions
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("%s/chat/completions", c.baseURL), bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("api error: status %d, body: %s", resp.StatusCode, string(body))
	}

	var gptResp domain.GPTResponse
	if err := json.NewDecoder(resp.Body).Decode(&gptResp); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return &gptResp, nil
}

