package postgres

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/oziev02/kenkostai/internal/domain"
)

// ProductRepository реализация репозитория товаров
type ProductRepository struct {
	db *pgxpool.Pool
}

// NewProductRepository создает новый репозиторий товаров
func NewProductRepository(db *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{db: db}
}

// Search выполняет поиск товаров по тексту
func (r *ProductRepository) Search(ctx context.Context, query string, limit int) ([]domain.Product, error) {
	searchQuery := fmt.Sprintf("%%%s%%", strings.ToLower(query))
	
	rows, err := r.db.Query(ctx, `
		SELECT id, name, description, price, category, in_stock, pharmacy_id
		FROM products
		WHERE LOWER(name) LIKE $1 OR LOWER(description) LIKE $1
		ORDER BY 
			CASE WHEN LOWER(name) LIKE $2 THEN 1 ELSE 2 END,
			name
		LIMIT $3
	`, searchQuery, strings.ToLower(query), limit)
	if err != nil {
		return nil, fmt.Errorf("query products: %w", err)
	}
	defer rows.Close()

	var products []domain.Product
	for rows.Next() {
		var p domain.Product
		err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Category, &p.InStock, &p.PharmacyID)
		if err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}
		products = append(products, p)
	}

	return products, rows.Err()
}

// GetByID получает товар по ID
func (r *ProductRepository) GetByID(ctx context.Context, id string) (*domain.Product, error) {
	var p domain.Product
	err := r.db.QueryRow(ctx, `
		SELECT id, name, description, price, category, in_stock, pharmacy_id
		FROM products
		WHERE id = $1
	`, id).Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Category, &p.InStock, &p.PharmacyID)
	if err != nil {
		return nil, fmt.Errorf("get product: %w", err)
	}
	return &p, nil
}

// VectorSearch выполняет векторный поиск товаров
func (r *ProductRepository) VectorSearch(ctx context.Context, embedding []float32, limit int) ([]domain.Product, error) {
	// Используем pgvector для поиска
	rows, err := r.db.Query(ctx, `
		SELECT p.id, p.name, p.description, p.price, p.category, p.in_stock, p.pharmacy_id
		FROM products p
		JOIN product_embeddings pe ON p.id = pe.product_id
		ORDER BY pe.embedding <-> $1::vector
		LIMIT $2
	`, embedding, limit)
	if err != nil {
		return nil, fmt.Errorf("vector search: %w", err)
	}
	defer rows.Close()

	var products []domain.Product
	for rows.Next() {
		var p domain.Product
		err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Category, &p.InStock, &p.PharmacyID)
		if err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}
		products = append(products, p)
	}

	return products, rows.Err()
}

