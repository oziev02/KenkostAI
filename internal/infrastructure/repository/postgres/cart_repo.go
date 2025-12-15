package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/oziev02/kenkostai/internal/domain"
)

// CartRepository реализация репозитория корзины
type CartRepository struct {
	db *pgxpool.Pool
}

// NewCartRepository создает новый репозиторий корзины
func NewCartRepository(db *pgxpool.Pool) *CartRepository {
	return &CartRepository{db: db}
}

// Get получает корзину пользователя
func (r *CartRepository) Get(ctx context.Context, userID string) (*domain.Cart, error) {
	var cart domain.Cart
	var itemsJSON []byte
	var pharmacyID *string

	err := r.db.QueryRow(ctx, `
		SELECT user_id, items, pharmacy_id
		FROM carts
		WHERE user_id = $1
	`, userID).Scan(&cart.UserID, &itemsJSON, &pharmacyID)
	if err != nil {
		// Если корзины нет, возвращаем пустую
		return &domain.Cart{
			UserID: userID,
			Items:  []domain.OrderItem{},
			Total:  0,
		}, nil
	}

	if err := json.Unmarshal(itemsJSON, &cart.Items); err != nil {
		return nil, fmt.Errorf("unmarshal items: %w", err)
	}

	if pharmacyID != nil {
		cart.PharmacyID = *pharmacyID
	}

	// Вычисляем итоговую сумму
	cart.Total = 0
	for _, item := range cart.Items {
		cart.Total += item.Price * float64(item.Quantity)
	}

	return &cart, nil
}

// Save сохраняет корзину
func (r *CartRepository) Save(ctx context.Context, cart *domain.Cart) error {
	itemsJSON, err := json.Marshal(cart.Items)
	if err != nil {
		return fmt.Errorf("marshal items: %w", err)
	}

	_, err = r.db.Exec(ctx, `
		INSERT INTO carts (user_id, items, pharmacy_id, updated_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (user_id) 
		DO UPDATE SET items = $2, pharmacy_id = $3, updated_at = NOW()
	`, cart.UserID, itemsJSON, cart.PharmacyID)
	if err != nil {
		return fmt.Errorf("save cart: %w", err)
	}

	return nil
}

// Clear очищает корзину
func (r *CartRepository) Clear(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `
		DELETE FROM carts WHERE user_id = $1
	`, userID)
	if err != nil {
		return fmt.Errorf("clear cart: %w", err)
	}
	return nil
}

// AddItem добавляет товар в корзину
func (r *CartRepository) AddItem(ctx context.Context, userID string, item domain.OrderItem) error {
	cart, err := r.Get(ctx, userID)
	if err != nil {
		return fmt.Errorf("get cart: %w", err)
	}

	// Проверяем, есть ли уже такой товар
	found := false
	for i := range cart.Items {
		if cart.Items[i].ProductID == item.ProductID {
			cart.Items[i].Quantity += item.Quantity
			found = true
			break
		}
	}

	if !found {
		cart.Items = append(cart.Items, item)
	}

	return r.Save(ctx, cart)
}

