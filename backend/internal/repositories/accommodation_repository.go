package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/models"
)

type AccommodationRepository struct {
	pool *pgxpool.Pool
}

func NewAccommodationRepository(pool *pgxpool.Pool) *AccommodationRepository {
	return &AccommodationRepository{pool: pool}
}

func (r *AccommodationRepository) ListActive(ctx context.Context) ([]models.Accommodation, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, name, accommodation_type, address, description
		FROM accommodations
		WHERE is_active
		ORDER BY name, id`)
	if err != nil {
		return nil, fmt.Errorf("list accommodations: %w", err)
	}
	defer rows.Close()

	out := []models.Accommodation{}
	for rows.Next() {
		var a models.Accommodation
		if err := rows.Scan(&a.ID, &a.Name, &a.AccommodationType, &a.Address, &a.Description); err != nil {
			return nil, fmt.Errorf("scan accommodation: %w", err)
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
