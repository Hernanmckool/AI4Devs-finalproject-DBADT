package services

import (
	"context"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/models"
)

const defaultBookingLimit = 20

// BookingAdminRepository consulta y resuelve solicitudes (SPEC-EF-02 §4).
type BookingAdminRepository interface {
	List(ctx context.Context, f models.BookingFilter) (models.BookingPage, error)
	Resolve(ctx context.Context, id, status string) error
}

type BookingAdminService struct {
	repo BookingAdminRepository
}

func NewBookingAdminService(repo BookingAdminRepository) *BookingAdminService {
	return &BookingAdminService{repo: repo}
}

// List valida los filtros (EF2-AC08) sin consultar la base si alguno es inválido.
func (s *BookingAdminService) List(ctx context.Context, in models.BookingQuery) (models.BookingList, error) {
	fields := map[string]string{}
	status := strings.TrimSpace(in.Status)
	switch status {
	case "", models.StatusPending, models.StatusConfirmed, models.StatusRejected:
	default:
		fields["status"] = "Valores permitidos: PENDING, CONFIRMED, REJECTED."
	}
	serviceType := strings.TrimSpace(in.ServiceType)
	switch serviceType {
	case "", models.ServiceTypeAccommodation, models.ServiceTypeTour:
	default:
		fields["service_type"] = "Valores permitidos: ACCOMMODATION, TOUR."
	}
	from, okFrom := parseOptionalDate(in.From)
	if !okFrom {
		fields["from"] = "Debe ser una fecha con formato AAAA-MM-DD."
	}
	to, okTo := parseOptionalDate(in.To)
	if !okTo {
		fields["to"] = "Debe ser una fecha con formato AAAA-MM-DD."
	}
	if from != nil && to != nil && to.Before(*from) {
		fields["to"] = "Debe ser igual o posterior a from."
	}
	page, ok := parsePositive(in.Page, 1)
	if !ok {
		fields["page"] = "Debe ser un número entero mayor o igual que 1."
	}
	limit, ok := parsePositive(in.Limit, defaultBookingLimit)
	if !ok || limit > maxAttractionLimit {
		fields["limit"] = "Debe estar entre 1 y 100."
	}
	if len(fields) > 0 {
		return models.BookingList{}, &models.ValidationError{Message: "Los parámetros de consulta no son válidos.", Fields: fields}
	}

	offset := int64(math.MaxInt64)
	if int64(page-1) <= math.MaxInt64/int64(limit) {
		offset = int64(page-1) * int64(limit)
	}
	res, err := s.repo.List(ctx, models.BookingFilter{
		Status: status, ServiceType: serviceType, From: from, To: to, Limit: limit, Offset: offset,
	})
	if err != nil {
		return models.BookingList{}, err
	}
	items := res.Items
	if items == nil {
		items = []models.BookingAdmin{}
	}
	return models.BookingList{Items: items, Page: page, Limit: limit, Total: res.Total, TotalPages: (res.Total + limit - 1) / limit}, nil
}

// parseOptionalDate acepta vacío (sin filtro) o una fecha AAAA-MM-DD real.
func parseOptionalDate(raw string) (*time.Time, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, true
	}
	d, err := time.Parse(time.DateOnly, raw)
	if err != nil {
		return nil, false
	}
	return &d, true
}

// Resolve valida id y estado (EF2-AC12) y aplica la transición atómica.
// Devuelve ErrBookingNotFound o *StatusConflict según el caso.
func (s *BookingAdminService) Resolve(ctx context.Context, id string, status *string) error {
	fields := map[string]string{}
	msg := "El estado solicitado no es válido."
	if _, err := uuid.Parse(id); err != nil || len(id) != 36 {
		fields["id"] = "Debe ser un UUID válido."
		msg = "La solicitud indicada no es válida."
	}
	if status == nil || (*status != models.StatusConfirmed && *status != models.StatusRejected) {
		fields["status"] = "Valores permitidos: CONFIRMED, REJECTED."
	}
	if len(fields) > 0 {
		return &models.ValidationError{Message: msg, Fields: fields}
	}
	return s.repo.Resolve(ctx, strings.ToLower(id), *status)
}
