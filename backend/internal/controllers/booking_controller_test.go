package controllers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/controllers"
	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/models"
	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/services"
)

const activeAccID = "8f7a2e41-1c99-4fd0-9b2c-87d9b10a6e13"

// fakeRepo simula PostgreSQL: solo activeAccID existe y está activo.
type fakeRepo struct{ calls []models.NewBookingRequest }

func (f *fakeRepo) Create(_ context.Context, b models.NewBookingRequest) (models.BookingRequestCreated, error) {
	f.calls = append(f.calls, b)
	if b.ServiceID != activeAccID {
		return models.BookingRequestCreated{}, models.ErrServiceNotAvailable
	}
	return models.BookingRequestCreated{
		ID: "b49ecb72-8a34-4cb2-82a9-bd2c2a9c0f31", Status: models.StatusPending,
		CreatedAt: time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC),
	}, nil
}

type noAccommodations struct{}

func (noAccommodations) List(context.Context, models.AccommodationQuery) ([]models.Accommodation, error) {
	return nil, nil
}

func newServer(repo *fakeRepo) http.Handler {
	return controllers.NewRouter(withAuth(controllers.Routes{
		Bookings:       controllers.NewBookingController(services.NewBookingService(repo)),
		Accommodations: controllers.NewAccommodationController(noAccommodations{}),
		Attractions:    controllers.NewAttractionController(services.NewAttractionService(&fakeAttractionRepo{})),
	}))
}

func post(t *testing.T, h http.Handler, body string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/booking-requests", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("respuesta no JSON (%d): %s", rec.Code, rec.Body.String())
	}
	return rec, out
}

func TestCreateBooking_ValidAccommodation_Returns201Pending(t *testing.T) {
	repo := &fakeRepo{}
	rec, out := post(t, newServer(repo), `{
		"accommodation_id": "`+activeAccID+`",
		"contact_name": "María González", "contact_email": "maria@example.com",
		"start_date": "2026-12-15", "end_date": "2026-12-18", "people_count": 2}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if out["status"] != "PENDING" || out["id"] == "" || out["message"] == "" || out["created_at"] == "" {
		t.Fatalf("respuesta incompleta: %v", out)
	}
	if len(repo.calls) != 1 {
		t.Fatalf("se esperaba 1 inserción, hubo %d", len(repo.calls))
	}
	got := repo.calls[0]
	if got.ServiceType != models.ServiceAccommodation || got.ContactPhone != nil || got.Observations != nil {
		t.Fatalf("datos mal mapeados: %+v", got)
	}
}

func TestCreateBooking_ValidationErrors_Return400WithoutPersisting(t *testing.T) {
	cases := []struct {
		name, body, field string
	}{
		{"salida igual a entrada", `{"accommodation_id":"` + activeAccID + `","contact_name":"A","contact_email":"a@example.com","start_date":"2026-12-15","end_date":"2026-12-15","people_count":1}`, "end_date"},
		{"salida anterior", `{"accommodation_id":"` + activeAccID + `","contact_name":"A","contact_email":"a@example.com","start_date":"2026-12-15","end_date":"2026-12-10","people_count":1}`, "end_date"},
		{"alojamiento sin salida", `{"accommodation_id":"` + activeAccID + `","contact_name":"A","contact_email":"a@example.com","start_date":"2026-12-15","people_count":1}`, "end_date"},
		{"sin nombre", `{"accommodation_id":"` + activeAccID + `","contact_name":"  ","contact_email":"a@example.com","start_date":"2026-12-15","end_date":"2026-12-16","people_count":1}`, "contact_name"},
		{"correo inválido", `{"accommodation_id":"` + activeAccID + `","contact_name":"A","contact_email":"no-es-correo","start_date":"2026-12-15","end_date":"2026-12-16","people_count":1}`, "contact_email"},
		{"sin correo", `{"tour_id":"a2b4569c-15d3-49c7-b6fa-980c35e0ab12","contact_name":"A","start_date":"2026-12-15","people_count":1}`, "contact_email"},
		{"personas cero", `{"accommodation_id":"` + activeAccID + `","contact_name":"A","contact_email":"a@example.com","start_date":"2026-12-15","end_date":"2026-12-16","people_count":0}`, "people_count"},
		{"ambos servicios", `{"accommodation_id":"` + activeAccID + `","tour_id":"a2b4569c-15d3-49c7-b6fa-980c35e0ab12","contact_name":"A","contact_email":"a@example.com","start_date":"2026-12-15","end_date":"2026-12-16","people_count":1}`, "tour_id"},
		{"ningún servicio", `{"contact_name":"A","contact_email":"a@example.com","start_date":"2026-12-15","people_count":1}`, "accommodation_id"},
		{"tour con salida", `{"tour_id":"a2b4569c-15d3-49c7-b6fa-980c35e0ab12","contact_name":"A","contact_email":"a@example.com","start_date":"2026-12-15","end_date":"2026-12-16","people_count":1}`, "end_date"},
		{"fecha mal formada", `{"accommodation_id":"` + activeAccID + `","contact_name":"A","contact_email":"a@example.com","start_date":"15/12/2026","end_date":"2026-12-16","people_count":1}`, "start_date"},
		{"uuid inválido", `{"accommodation_id":"123","contact_name":"A","contact_email":"a@example.com","start_date":"2026-12-15","end_date":"2026-12-16","people_count":1}`, "accommodation_id"},
		{"tipo incorrecto", `{"accommodation_id":"` + activeAccID + `","people_count":"dos"}`, "people_count"},
		{"JSON mal formado", `{"accommodation_id":`, "body"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepo{}
			rec, out := post(t, newServer(repo), tc.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
			}
			if out["error"] != "VALIDATION_ERROR" {
				t.Fatalf("error = %v", out["error"])
			}
			details, _ := out["details"].(map[string]any)
			if _, ok := details[tc.field]; !ok {
				t.Fatalf("falta details.%s en %v", tc.field, out)
			}
			if len(repo.calls) != 0 {
				t.Fatalf("no debía llegar al repositorio")
			}
		})
	}
}

func TestCreateBooking_InactiveService_Returns404(t *testing.T) {
	rec, out := post(t, newServer(&fakeRepo{}), `{
		"accommodation_id": "5e6f7a8b-9c0d-4e1f-8a2b-3c4d5e6f7a8b",
		"contact_name": "A", "contact_email": "a@example.com",
		"start_date": "2026-12-15", "end_date": "2026-12-16", "people_count": 1}`)
	if rec.Code != http.StatusNotFound || out["error"] != "SERVICE_NOT_AVAILABLE" {
		t.Fatalf("status = %d, body = %v", rec.Code, out)
	}
}
