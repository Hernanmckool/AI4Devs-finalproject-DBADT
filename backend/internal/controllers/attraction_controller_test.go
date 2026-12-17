package controllers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/controllers"
	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/models"
	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/services"
)

// fakeAttractionRepo registra los filtros recibidos y devuelve un catálogo vacío.
type fakeAttractionRepo struct{ calls []models.AttractionFilter }

func (f *fakeAttractionRepo) List(_ context.Context, filter models.AttractionFilter) (models.AttractionPage, error) {
	f.calls = append(f.calls, filter)
	return models.AttractionPage{Items: []models.Attraction{}, Total: 0}, nil
}

func (f *fakeAttractionRepo) ListCategories(context.Context) ([]models.Category, error) {
	return []models.Category{}, nil
}

func newAttractionServer(repo *fakeAttractionRepo) http.Handler {
	return controllers.NewRouter(withAuth(controllers.Routes{
		Bookings:       controllers.NewBookingController(services.NewBookingService(&fakeRepo{})),
		Accommodations: controllers.NewAccommodationController(noAccommodations{}),
		Attractions:    controllers.NewAttractionController(services.NewAttractionService(repo)),
	}))
}

func get(t *testing.T, h http.Handler, target string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("respuesta no JSON (%d): %s", rec.Code, rec.Body.String())
	}
	return rec, out
}

// UNIT-A01 (EF1-AC09): parámetros inválidos → 400 con details por campo, sin consultar la base.
func TestListAttractions_InvalidParams_Return400(t *testing.T) {
	long := strings.Repeat("a", 101)
	cases := []struct {
		name, query, field string
	}{
		{"page cero", "page=0", "page"},
		{"page negativa", "page=-3", "page"},
		{"page no entera", "page=abc", "page"},
		{"page decimal", "page=1.5", "page"},
		{"limit cero", "limit=0", "limit"},
		{"limit mayor que 100", "limit=101", "limit"},
		{"limit no entero", "limit=diez", "limit"},
		{"q de 101 caracteres", "q=" + long, "q"},
		// PostgreSQL rechaza estos textos: deben ser 400, no 500 (revisión de F3).
		{"q con byte nulo", "q=a%00b", "q"},
		{"q con UTF-8 inválido", "q=%FF", "q"},
		{"category con byte nulo", "category=%00", "category"},
		{"category con UTF-8 inválido", "category=%C3", "category"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeAttractionRepo{}
			rec, out := get(t, newAttractionServer(repo), "/api/v1/attractions?"+tc.query)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, quiero 400; cuerpo %v", rec.Code, out)
			}
			if out["error"] != "VALIDATION_ERROR" {
				t.Errorf("error = %v, quiero VALIDATION_ERROR", out["error"])
			}
			details, _ := out["details"].(map[string]any)
			if _, ok := details[tc.field]; !ok {
				t.Errorf("details = %v, falta el campo %q", details, tc.field)
			}
			if len(repo.calls) != 0 {
				t.Errorf("se consultó el repositorio con parámetros inválidos: %v", repo.calls)
			}
		})
	}
}

// Los valores por defecto y la normalización llegan al repositorio (EF1-AC07, D-EF-03).
func TestListAttractions_DefaultsAndNormalization(t *testing.T) {
	repo := &fakeAttractionRepo{}
	rec, out := get(t, newAttractionServer(repo), "/api/v1/attractions?q=%20%20Obelisco%20&category=%20historico%20")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quiero 200; cuerpo %v", rec.Code, out)
	}
	if len(repo.calls) != 1 {
		t.Fatalf("llamadas al repositorio = %d, quiero 1", len(repo.calls))
	}
	got := repo.calls[0]
	want := models.AttractionFilter{Q: "Obelisco", Category: "historico", Limit: 20, Offset: 0}
	if got != want {
		t.Errorf("filtro = %+v, quiero %+v", got, want)
	}
	pag, _ := out["pagination"].(map[string]any)
	if pag["page"] != float64(1) || pag["limit"] != float64(20) || pag["total"] != float64(0) || pag["total_pages"] != float64(0) {
		t.Errorf("pagination = %v", pag)
	}
	if data, ok := out["data"].([]any); !ok || len(data) != 0 {
		t.Errorf("data = %#v, quiero lista vacía (no null)", out["data"])
	}
}

// La página se traduce a desplazamiento: page=3, limit=10 → offset 20.
func TestListAttractions_PageToOffset(t *testing.T) {
	repo := &fakeAttractionRepo{}
	rec, _ := get(t, newAttractionServer(repo), "/api/v1/attractions?page=3&limit=10")
	if rec.Code != http.StatusOK || len(repo.calls) != 1 {
		t.Fatalf("status = %d, llamadas = %d", rec.Code, len(repo.calls))
	}
	if got := repo.calls[0]; got.Limit != 10 || got.Offset != 20 {
		t.Errorf("filtro = %+v, quiero limit 10 y offset 20", got)
	}
}
