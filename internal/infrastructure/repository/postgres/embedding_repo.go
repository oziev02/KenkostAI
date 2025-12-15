package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// EmbeddingRepository реализация репозитория эмбеддингов
type EmbeddingRepository struct {
	db     *pgxpool.Pool
	apiKey string
	apiURL string
}

// NewEmbeddingRepository создает новый репозиторий эмбеддингов
func NewEmbeddingRepository(db *pgxpool.Pool, apiKey, apiURL string) *EmbeddingRepository {
	if apiURL == "" {
		apiURL = "https://api.openai.com/v1"
	}
	return &EmbeddingRepository{
		db:     db,
		apiKey: apiKey,
		apiURL: apiURL,
	}
}

// GetProductEmbedding получает эмбеддинг товара из БД
func (r *EmbeddingRepository) GetProductEmbedding(ctx context.Context, productID string) ([]float32, error) {
	var embedding []float32
	err := r.db.QueryRow(ctx, `
		SELECT embedding
		FROM product_embeddings
		WHERE product_id = $1
	`, productID).Scan(&embedding)
	if err != nil {
		return nil, fmt.Errorf("get embedding: %w", err)
	}
	return embedding, nil
}

// CreateEmbedding создает эмбеддинг для текста через OpenAI API
func (r *EmbeddingRepository) CreateEmbedding(ctx context.Context, text string) ([]float32, error) {
	reqBody := map[string]interface{}{
		"input": text,
		"model": "text-embedding-ada-002",
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("%s/embeddings", r.apiURL), strings.NewReader(string(jsonData)))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", r.apiKey))

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("api error: status %d, body: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Data []struct {
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	if len(result.Data) == 0 {
		return nil, fmt.Errorf("empty embedding response")
	}

	return result.Data[0].Embedding, nil
}

