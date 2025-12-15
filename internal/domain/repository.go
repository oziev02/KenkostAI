package domain

import "context"

// ProductRepository интерфейс для работы с товарами
type ProductRepository interface {
	Search(ctx context.Context, query string, limit int) ([]Product, error)
	GetByID(ctx context.Context, id string) (*Product, error)
	VectorSearch(ctx context.Context, embedding []float32, limit int) ([]Product, error)
}

// PharmacyRepository интерфейс для работы с аптеками
type PharmacyRepository interface {
	FindNearby(ctx context.Context, lat, lon float64, radiusKm float64) ([]Pharmacy, error)
	GetByID(ctx context.Context, id string) (*Pharmacy, error)
}

// CartRepository интерфейс для работы с корзиной
type CartRepository interface {
	Get(ctx context.Context, userID string) (*Cart, error)
	Save(ctx context.Context, cart *Cart) error
	Clear(ctx context.Context, userID string) error
	AddItem(ctx context.Context, userID string, item OrderItem) error
}

// EmbeddingRepository интерфейс для работы с эмбеддингами
type EmbeddingRepository interface {
	GetProductEmbedding(ctx context.Context, productID string) ([]float32, error)
	CreateEmbedding(ctx context.Context, text string) ([]float32, error)
}

