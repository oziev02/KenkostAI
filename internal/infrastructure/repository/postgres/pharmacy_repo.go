package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/oziev02/kenkostai/internal/domain"
)

// PharmacyRepository реализация репозитория аптек
type PharmacyRepository struct {
	db *pgxpool.Pool
}

// NewPharmacyRepository создает новый репозиторий аптек
func NewPharmacyRepository(db *pgxpool.Pool) *PharmacyRepository {
	return &PharmacyRepository{db: db}
}

// FindNearby находит ближайшие аптеки
func (r *PharmacyRepository) FindNearby(ctx context.Context, lat, lon float64, radiusKm float64) ([]domain.Pharmacy, error) {
	rows, err := r.db.Query(ctx, `
		SELECT 
			id, name, address, lat, lon,
			(6371 * acos(
				cos(radians($1)) * cos(radians(lat)) * 
				cos(radians(lon) - radians($2)) + 
				sin(radians($1)) * sin(radians(lat))
			)) AS distance
		FROM pharmacies
		WHERE (6371 * acos(
			cos(radians($1)) * cos(radians(lat)) * 
			cos(radians(lon) - radians($2)) + 
			sin(radians($1)) * sin(radians(lat))
		)) <= $3
		ORDER BY distance
		LIMIT 20
	`, lat, lon, radiusKm)
	if err != nil {
		return nil, fmt.Errorf("query pharmacies: %w", err)
	}
	defer rows.Close()

	var pharmacies []domain.Pharmacy
	for rows.Next() {
		var p domain.Pharmacy
		err := rows.Scan(&p.ID, &p.Name, &p.Address, &p.Lat, &p.Lon, &p.Distance)
		if err != nil {
			return nil, fmt.Errorf("scan pharmacy: %w", err)
		}
		pharmacies = append(pharmacies, p)
	}

	return pharmacies, rows.Err()
}

// GetByID получает аптеку по ID
func (r *PharmacyRepository) GetByID(ctx context.Context, id string) (*domain.Pharmacy, error) {
	var p domain.Pharmacy
	err := r.db.QueryRow(ctx, `
		SELECT id, name, address, lat, lon
		FROM pharmacies
		WHERE id = $1
	`, id).Scan(&p.ID, &p.Name, &p.Address, &p.Lat, &p.Lon)
	if err != nil {
		return nil, fmt.Errorf("get pharmacy: %w", err)
	}
	return &p, nil
}

