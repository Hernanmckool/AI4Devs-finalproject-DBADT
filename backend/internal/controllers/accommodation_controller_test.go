package controllers_test

import (
	"context"
	"net/http"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/controllers"
	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/models"
	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/services"
)

type fakeAccommodationRepo struct {
	calls []models.AccommodationFilter
	items []models.Accommodation
}

func (f *fakeAccommodationRepo) List(_ context.Context, filter models.AccommodationFilter) ([]models.Accommodation, error) {
	f.calls = append(f.calls, filter)
	return f.items, nil
}

func newAccommodationServer(repo *fakeAccommodationRepo) http.Handler {
	return controllers.NewRouter(withAuth(controllers.Routes{
		Bookings:       controllers.NewBookingController(services.NewBookingService(&fakeRepo{})),
		Accommodations: controllers.NewAccommodationController(services.NewAccommodationService(repo)),
		Attractions:    controllers.NewAttractionController(services.NewAttractionService(&fakeAttractionRepo{})),
	}))
}

func strp(s string) *string { return &s }

// UNIT-D05 (EF4-AC06): campos públicos de AccommodationSummary; nunca slug ni autorización.
func TestListAccommodations_DirectoryFields(t *testing.T) {
	at := time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)
	repo := &fakeAccommodationRepo{items: []models.Accommodation{{
		ID: "a1", Name: "Hotel Jirahara", AccommodationType: "HOTEL", ListingMode: models.ListingDirectory,
		Locality: strp("Barquisimeto"), Zone: strp("Nueva Segovia"), OfficialURL: strp("https://www.jiraharahotel.com.ve/"),
		VerifiedAt: &at, VerificationMethod: strp("SITIO_OFICIAL"),
	}}}
	rec, out := get(t, newAccommodationServer(repo), "/api/v1/accommodations")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	item := out["data"].([]any)[0].(map[string]any)
	keys := make([]string, 0, len(item))
	for k := range item {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	want := "accommodation_type,address,description,id,is_demo,listing_mode,locality,name,official_url,verification_method,verified_at,zone"
	if strings.Join(keys, ",") != want {
		t.Fatalf("campos = %v", keys)
	}
	if item["verified_at"] != "2026-12-18" || item["listing_mode"] != "DIRECTORIO" || item["is_demo"] != false {
		t.Fatalf("valores = %v", item)
	}
}

// UNIT-D06 (§4.1): filtros normalizados; sin filtros = cadenas vacías.
func TestListAccommodations_Filters(t *testing.T) {
	repo := &fakeAccommodationRepo{}
	h := newAccommodationServer(repo)
	get(t, h, "/api/v1/accommodations")
	get(t, h, "/api/v1/accommodations?type=posada&locality=%20Cabudare%20&listing_mode=directorio")
	if len(repo.calls) != 2 {
		t.Fatalf("llamadas = %d", len(repo.calls))
	}
	if (repo.calls[0] != models.AccommodationFilter{}) {
		t.Errorf("sin filtros: %+v", repo.calls[0])
	}
	if want := (models.AccommodationFilter{Type: "POSADA", Locality: "Cabudare", ListingMode: "DIRECTORIO"}); repo.calls[1] != want {
		t.Errorf("filtros = %+v, se esperaba %+v", repo.calls[1], want)
	}
}

// UNIT-D07 (§4.1): valores fuera de dominio → 400 sin consultar la base.
func TestListAccommodations_InvalidFilters_Return400(t *testing.T) {
	cases := map[string]string{
		"type=CASTILLO":                       "type",
		"listing_mode=PUBLICO":                "listing_mode",
		"locality=" + strings.Repeat("a", 81): "locality",
		"locality=Barquisimeto%00":            "locality",
	}
	for q, field := range cases {
		repo := &fakeAccommodationRepo{}
		rec, out := get(t, newAccommodationServer(repo), "/api/v1/accommodations?"+q)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d", q, rec.Code)
			continue
		}
		if _, ok := out["details"].(map[string]any)[field]; !ok {
			t.Errorf("%s: falta details.%s (%v)", q, field, out)
		}
		if len(repo.calls) != 0 {
			t.Errorf("%s: no debe consultar la base", q)
		}
	}
}
