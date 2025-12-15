package domain

// OrderItem представляет товар в корзине
type OrderItem struct {
	ProductID string  `json:"product_id"`
	Name      string  `json:"name"`
	Quantity  int     `json:"quantity"`
	Price     float64 `json:"price"`
}

// Cart представляет корзину клиента
type Cart struct {
	UserID    string      `json:"user_id"`
	Items     []OrderItem `json:"items"`
	Total     float64     `json:"total"`
	PharmacyID string     `json:"pharmacy_id,omitempty"`
}

// OrderRequest представляет запрос на создание заказа
type OrderRequest struct {
	UserID      string      `json:"user_id"`
	Items       []OrderItem `json:"items"`
	Address     string      `json:"address,omitempty"`
	PaymentMethod string    `json:"payment_method,omitempty"`
	PharmacyID  string      `json:"pharmacy_id,omitempty"`
}

