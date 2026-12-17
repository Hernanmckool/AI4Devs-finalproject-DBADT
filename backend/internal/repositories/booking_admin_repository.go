package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/models"
)

// Filtros de la bandeja (SPEC-EF-02 §4). Parámetros: $1 status, $2 service_type,
// $3 from y $4 to sobre start_date (inclusivos). NULL significa "sin filtrar".
const bookingFilterSQL = `
	FROM booking_requests b
	LEFT JOIN accommodations a ON a.id = b.accommodation_id
	LEFT JOIN tours t ON t.id = b.tour_id
	WHERE ($1::text IS NULL OR b.status = $1)
	  AND ($2::text IS NULL
	       OR ($2 = 'ACCOMMODATION' AND b.accommodation_id IS NOT NULL)
	       OR ($2 = 'TOUR' AND b.tour_id IS NOT NULL))
	  AND ($3::date IS NULL OR b.start_date >= $3)
	  AND ($4::date IS NULL OR b.start_date <= $4)`

func nullable(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// List devuelve una página de solicitudes y el total, con la misma instantánea.
func (r *BookingRepository) List(ctx context.Context, f models.BookingFilter) (models.BookingPage, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return models.BookingPage{}, fmt.Errorf("begin bookings tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	args := []any{nullable(f.Status), nullable(f.ServiceType), f.From, f.To}
	var page models.BookingPage
	if err := tx.QueryRow(ctx, `SELECT count(*)`+bookingFilterSQL, args...).Scan(&page.Total); err != nil {
		return models.BookingPage{}, fmt.Errorf("count bookings: %w", err)
	}
	rows, err := tx.Query(ctx, `
	SELECT b.id::text, b.status,
	       CASE WHEN b.accommodation_id IS NOT NULL THEN 'ACCOMMODATION' ELSE 'TOUR' END,
	       COALESCE(b.accommodation_id, b.tour_id)::text,
	       COALESCE(a.name, t.name),
	       b.contact_name, b.contact_email, b.contact_phone,
	       b.start_date, b.end_date, b.people_count, b.observations, b.created_at`+bookingFilterSQL+`
	ORDER BY b.created_at DESC, b.id DESC
	LIMIT $5 OFFSET $6`, append(args, f.Limit, f.Offset)...)
	if err != nil {
		return models.BookingPage{}, fmt.Errorf("list bookings: %w", err)
	}
	defer rows.Close()
	page.Items = []models.BookingAdmin{}
	for rows.Next() {
		var b models.BookingAdmin
		if err := rows.Scan(&b.ID, &b.Status, &b.ServiceType, &b.ServiceID, &b.ServiceName,
			&b.ContactName, &b.ContactEmail, &b.ContactPhone,
			&b.StartDate, &b.EndDate, &b.PeopleCount, &b.Observations, &b.CreatedAt); err != nil {
			return models.BookingPage{}, fmt.Errorf("scan booking: %w", err)
		}
		page.Items = append(page.Items, b)
	}
	if err := rows.Err(); err != nil {
		return models.BookingPage{}, fmt.Errorf("list bookings: %w", err)
	}
	return page, nil
}

// Resolve aplica PENDING → status con una sola sentencia condicional (SPEC-EF-02 §4,
// DC-14): si dos administradores resuelven a la vez, PostgreSQL serializa las
// actualizaciones de la fila y solo una encuentra status = 'PENDING'. Si no se
// actualiza nada, se lee el estado para distinguir 404 de 409.
func (r *BookingRepository) Resolve(ctx context.Context, id, status string) error {
	var got string
	err := r.pool.QueryRow(ctx, `
	UPDATE booking_requests SET status = $2
	WHERE id = $1 AND status = 'PENDING'
	RETURNING status`, id, status).Scan(&got)
	if err == nil {
		return nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("resolve booking: %w", err)
	}
	var current string
	err = r.pool.QueryRow(ctx, `SELECT status FROM booking_requests WHERE id = $1`, id).Scan(&current)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.ErrBookingNotFound
	}
	if err != nil {
		return fmt.Errorf("read booking status: %w", err)
	}
	return &models.StatusConflict{Current: current, Requested: status}
}
