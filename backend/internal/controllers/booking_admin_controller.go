package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/dto"
	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/models"
)

type BookingAdministrator interface {
	List(ctx context.Context, q models.BookingQuery) (models.BookingList, error)
	Resolve(ctx context.Context, id string, status *string) error
}

// BookingAdminController atiende las operaciones administrativas de HU-003.
// Siempre se monta detrás de RequireAdmin.
type BookingAdminController struct {
	svc BookingAdministrator
	log *slog.Logger
}

func NewBookingAdminController(svc BookingAdministrator, log *slog.Logger) *BookingAdminController {
	return &BookingAdminController{svc: svc, log: log}
}

// List atiende GET /api/v1/booking-requests (EF2-AC06 a EF2-AC08).
func (c *BookingAdminController) List(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()
	res, err := c.svc.List(r.Context(), models.BookingQuery{
		Status: qs.Get("status"), ServiceType: qs.Get("service_type"),
		From: qs.Get("from"), To: qs.Get("to"), Page: qs.Get("page"), Limit: qs.Get("limit"),
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	out := dto.BookingAdminList{
		Data:       make([]dto.BookingRequestAdmin, 0, len(res.Items)),
		Pagination: dto.Pagination{Page: res.Page, Limit: res.Limit, Total: res.Total, TotalPages: res.TotalPages},
	}
	for _, b := range res.Items {
		item := dto.BookingRequestAdmin{
			ID: b.ID, Status: b.Status,
			Service:     dto.BookingService{Type: b.ServiceType, ID: b.ServiceID, Name: b.ServiceName},
			ContactName: b.ContactName, ContactEmail: b.ContactEmail, ContactPhone: b.ContactPhone,
			StartDate: b.StartDate.Format(time.DateOnly), PeopleCount: b.PeopleCount,
			Observations: b.Observations, CreatedAt: b.CreatedAt.UTC(),
		}
		if b.EndDate != nil {
			d := b.EndDate.Format(time.DateOnly)
			item.EndDate = &d
		}
		out.Data = append(out.Data, item)
	}
	writeJSON(w, http.StatusOK, out)
}

var resolvedMessages = map[string]string{
	models.StatusConfirmed: "La solicitud fue confirmada correctamente.",
	models.StatusRejected:  "La solicitud fue rechazada correctamente.",
}

// UpdateStatus atiende PATCH /api/v1/booking-requests/{id}/status (EF2-AC09 a EF2-AC12).
func (c *BookingAdminController) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	attrs := []any{"user_id", AdminID(r.Context())}
	if _, err := uuid.Parse(id); err == nil {
		attrs = append(attrs, "booking_id", id)
	}

	var in dto.BookingStatusUpdate
	if err := decodeStrictJSON(w, r, &in); err != nil {
		logEvent(c.log, r, "booking.resolve", "invalid_request", attrs...)
		writeError(w, r, err)
		return
	}
	if in.Status != nil {
		attrs = append(attrs, "requested_status", *in.Status)
	}
	err := c.svc.Resolve(r.Context(), id, in.Status)
	var conflict *models.StatusConflict
	var ve *models.ValidationError
	switch {
	case err == nil:
		logEvent(c.log, r, "booking.resolve", "success", append(attrs, "from_status", models.StatusPending)...)
		writeJSON(w, http.StatusOK, dto.BookingStatusResponse{ID: id, Status: *in.Status, Message: resolvedMessages[*in.Status]})
	case errors.As(err, &conflict):
		logEvent(c.log, r, "booking.resolve", "conflict", append(attrs, "from_status", conflict.Current)...)
		writeJSON(w, http.StatusConflict, dto.Error{
			Error: "INVALID_STATUS_TRANSITION", Message: "La solicitud ya fue resuelta.",
			Details: map[string]string{"current_status": conflict.Current, "requested_status": conflict.Requested},
		})
	case errors.Is(err, models.ErrBookingNotFound):
		logEvent(c.log, r, "booking.resolve", "not_found", attrs...)
		writeJSON(w, http.StatusNotFound, dto.Error{Error: "NOT_FOUND", Message: "La solicitud indicada no existe."})
	case errors.As(err, &ve):
		logEvent(c.log, r, "booking.resolve", "invalid_request", attrs...)
		writeError(w, r, err)
	default:
		logEvent(c.log, r, "booking.resolve", "error", attrs...)
		writeError(w, r, err)
	}
}

// decodeStrictJSON es decodeJSON con propiedades adicionales prohibidas
// (BookingStatusUpdate declara additionalProperties: false).
func decodeStrictJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		details := map[string]string{"body": "Debe ser un objeto JSON válido con solo la propiedad status."}
		var te *json.UnmarshalTypeError
		if errors.As(err, &te) && te.Field != "" {
			details = map[string]string{te.Field: "Tipo de dato inválido."}
		}
		return &models.ValidationError{Message: "El estado solicitado no es válido.", Fields: details}
	}
	if dec.More() {
		return &models.ValidationError{Message: "El estado solicitado no es válido.", Fields: map[string]string{"body": "Debe contener un único objeto JSON."}}
	}
	return nil
}
