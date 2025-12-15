package domain

// Product представляет товар
type Product struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Category    string  `json:"category"`
	InStock     bool    `json:"in_stock"`
	PharmacyID  string  `json:"pharmacy_id,omitempty"`
}

// Pharmacy представляет аптеку
type Pharmacy struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Address  string  `json:"address"`
	Distance float64 `json:"distance,omitempty"` // в км
	Lat      float64 `json:"lat"`
	Lon      float64 `json:"lon"`
}

// SearchResult представляет результат поиска
type SearchResult struct {
	Products []Product `json:"products"`
	Total    int       `json:"total"`
	Query    string    `json:"query"`
}

