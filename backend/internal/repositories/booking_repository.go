// Package repositories encapsula el acceso a PostgreSQL con consultas parametrizadas.
package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/models"
)

type BookingRepository struct {
	pool *pgxpool.Pool
}

func NewBookingRepository(pool *pgxpool.Pool) *BookingRepository {
	return &BookingRepository{pool: pool}
}

// D-E2-07: la verificación "servicio activo" y la inserción ocurren en una sola
// sentencia; si el servicio no existe o está inactivo no se inserta ninguna fila.
// D-EF-22 (SPEC-EF-04 §4.2): un alojamiento solo admite solicitudes en modo
// SOLICITUD_HABILITADA y, si es real, con verificación vigente. Un alojamiento
// del directorio responde igual que uno inexistente (ErrServiceNotAvailable → 404).
const insertAccommodationBooking = `
INSERT INTO booking_requests
    (accommodation_id, contact_name, contact_email, contact_phone,
     start_date, end_date, people_count, observations)
SELECT a.id, $2, $3, $4, $5, $6, $7, $8
FROM accommodations a
WHERE a.id = $1 AND a.is_active
  AND a.listing_mode = 'SOLICITUD_HABILITADA'
  AND (a.is_demo OR a.verified_at >= CURRENT_DATE - INTERVAL '12 months')
RETURNING id::text, status, created_at`

const insertTourBooking = `
INSERT INTO booking_requests
    (tour_id, contact_name, contact_email, contact_phone,
     start_date, end_date, people_count, observations)
SELECT t.id, $2, $3, $4, $5, $6, $7, $8
FROM tours t
WHERE t.id = $1 AND t.is_active
RETURNING id::text, status, created_at`

func (r *BookingRepository) Create(ctx context.Context, b models.NewBookingRequest) (models.BookingRequestCreated, error) {
	query := insertAccommodationBooking
	if b.ServiceType == models.ServiceTour {
		query = insertTourBooking
	}

	var out models.BookingRequestCreated
	err := r.pool.QueryRow(ctx, query,
		b.ServiceID, b.ContactName, b.ContactEmail, b.ContactPhone,
		b.StartDate, b.EndDate, b.PeopleCount, b.Observations,
	).Scan(&out.ID, &out.Status, &out.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, models.ErrServiceNotAvailable
	}
	if err != nil {
		return out, fmt.Errorf("insert booking request: %w", err)
	}
	return out, nil
}
