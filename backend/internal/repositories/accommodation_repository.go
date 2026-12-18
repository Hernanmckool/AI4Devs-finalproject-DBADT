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

// List devuelve los alojamientos activos que son demo o tienen una verificación
// de 12 meses o menos (D-EF-20). Nunca lee accommodation_candidates (D-EF-18).
// Los filtros vacíos no se aplican.
func (r *AccommodationRepository) List(ctx context.Context, f models.AccommodationFilter) ([]models.Accommodation, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, name, accommodation_type, address, description,
		       listing_mode, is_demo, locality, zone, official_url, verified_at, verification_method
		FROM accommodations
		WHERE is_active
		  AND (is_demo OR verified_at >= CURRENT_DATE - INTERVAL '12 months')
		  AND ($1 = '' OR accommodation_type = $1)
		  AND ($2 = '' OR lower(locality) = lower($2))
		  AND ($3 = '' OR listing_mode = $3)
		ORDER BY name, id`, f.Type, f.Locality, f.ListingMode)
	if err != nil {
		return nil, fmt.Errorf("list accommodations: %w", err)
	}
	defer rows.Close()

	out := []models.Accommodation{}
	for rows.Next() {
		var a models.Accommodation
		if err := rows.Scan(&a.ID, &a.Name, &a.AccommodationType, &a.Address, &a.Description,
			&a.ListingMode, &a.IsDemo, &a.Locality, &a.Zone, &a.OfficialURL, &a.VerifiedAt, &a.VerificationMethod); err != nil {
			return nil, fmt.Errorf("scan accommodation: %w", err)
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
