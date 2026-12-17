package controllers_test

// UNIT-B01 y UNIT-S01 de SPEC-EF-02 §6, con las rutas reales detrás de RequireAdmin.

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/controllers"
	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/models"
	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/services"
)

const bookingID = "b49ecb72-8a34-4cb2-82a9-bd2c2a9c0f31"

type fakeAdminRepo struct {
	lists    []models.BookingFilter
	resolves []string
	resolve  error
}

func (f *fakeAdminRepo) List(_ context.Context, fl models.BookingFilter) (models.BookingPage, error) {
	f.lists = append(f.lists, fl)
	end := time.Date(2027, 1, 12, 0, 0, 0, 0, time.UTC)
	return models.BookingPage{Total: 1, Items: []models.BookingAdmin{{
		ID: bookingID, Status: models.StatusPending, ServiceType: models.ServiceTypeAccommodation,
		ServiceID: activeAccID, ServiceName: "Hotel Crepúsculo Demo", ContactName: "Visitante", ContactEmail: "v@example.com",
		StartDate: time.Date(2027, 1, 10, 0, 0, 0, 0, time.UTC), EndDate: &end, PeopleCount: 2, CreatedAt: fixedNow,
	}}}, nil
}

func (f *fakeAdminRepo) Resolve(_ context.Context, id, status string) error {
	f.resolves = append(f.resolves, id+":"+status)
	return f.resolve
}

type adminEnv struct {
	h     http.Handler
	repo  *fakeAdminRepo
	token string
	logs  *logBuffer
}

func newAdminEnv(t *testing.T) *adminEnv {
	t.Helper()
	authSvc, err := services.NewAuthService(newUserRepo(), testSecret)
	if err != nil {
		t.Fatal(err)
	}
	authSvc.WithClock(func() time.Time { return fixedNow })
	logs := &logBuffer{}
	log := newJSONLogger(logs)
	repo := &fakeAdminRepo{}
	h := controllers.NewRouter(withAuth(controllers.Routes{
		Bookings:       controllers.NewBookingController(services.NewBookingService(&fakeRepo{})),
		Accommodations: controllers.NewAccommodationController(noAccommodations{}),
		Attractions:    controllers.NewAttractionController(services.NewAttractionService(&fakeAttractionRepo{})),
		Auth:           controllers.NewAuthController(authSvc, log),
		BookingAdmin:   controllers.NewBookingAdminController(services.NewBookingAdminService(repo), log),
	}))
	return &adminEnv{h: h, repo: repo, token: sign(t, jwt.SigningMethodHS256, testSecret, validClaims(adminID)), logs: logs}
}

func (e *adminEnv) do(t *testing.T, method, target, body, token string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("respuesta no JSON (%d): %s", rec.Code, rec.Body.String())
	}
	return rec.Code, out
}

func TestAdminRoutes_RequireAdmin(t *testing.T) {
	e := newAdminEnv(t)
	tourist := sign(t, jwt.SigningMethodHS256, testSecret, validClaims(touristID))
	for _, rt := range [][2]string{{http.MethodGet, "/api/v1/booking-requests"}, {http.MethodPatch, "/api/v1/booking-requests/" + bookingID + "/status"}} {
		if code, out := e.do(t, rt[0], rt[1], `{"status":"CONFIRMED"}`, ""); code != 401 || out["error"] != "AUTHENTICATION_REQUIRED" {
			t.Errorf("%s sin token: %d %v", rt[1], code, out)
		}
		if code, out := e.do(t, rt[0], rt[1], `{"status":"CONFIRMED"}`, tourist); code != 403 || out["error"] != "FORBIDDEN" {
			t.Errorf("%s TOURIST: %d %v", rt[1], code, out)
		}
	}
	if len(e.repo.lists)+len(e.repo.resolves) != 0 {
		t.Errorf("se consultó el repositorio sin autorización")
	}
	if code, _ := e.do(t, http.MethodPost, "/api/v1/booking-requests", `{}`, ""); code != http.StatusBadRequest {
		t.Errorf("POST público afectado: %d", code)
	}
}

// EF2-AC06/AC07: forma del elemento y filtros que llegan al repositorio.
func TestListBookings_ShapeAndFilters(t *testing.T) {
	e := newAdminEnv(t)
	code, out := e.do(t, http.MethodGet, "/api/v1/booking-requests?status=PENDING&service_type=ACCOMMODATION&from=2027-01-01&to=2027-01-31&page=2&limit=5", "", e.token)
	if code != 200 {
		t.Fatalf("got %d %v", code, out)
	}
	f := e.repo.lists[0]
	if f.Status != "PENDING" || f.ServiceType != "ACCOMMODATION" || f.From.Format(time.DateOnly) != "2027-01-01" || f.To.Format(time.DateOnly) != "2027-01-31" || f.Limit != 5 || f.Offset != 5 {
		t.Errorf("filtro = %+v", f)
	}
	item := out["data"].([]any)[0].(map[string]any)
	for k, want := range map[string]any{"id": bookingID, "status": "PENDING", "start_date": "2027-01-10", "end_date": "2027-01-12", "contact_phone": nil, "observations": nil, "created_at": "2026-12-17T12:00:00Z"} {
		if item[k] != want {
			t.Errorf("%s = %v, se esperaba %v", k, item[k], want)
		}
	}
	if svc := item["service"].(map[string]any); svc["type"] != "ACCOMMODATION" || svc["name"] != "Hotel Crepúsculo Demo" {
		t.Errorf("service = %v", svc)
	}
	if p := out["pagination"].(map[string]any); p["page"] != 2.0 || p["total"] != 1.0 || p["total_pages"] != 1.0 {
		t.Errorf("pagination = %v", p)
	}
	_, out = e.do(t, http.MethodGet, "/api/v1/booking-requests", "", e.token)
	if f := e.repo.lists[1]; f.Status != "" || f.From != nil || f.Limit != 20 || f.Offset != 0 {
		t.Errorf("sin filtros = %+v", f)
	}
}

// UNIT-B01 / EF2-AC08
func TestListBookings_InvalidParams_400(t *testing.T) {
	cases := map[string]struct{ qs, field string }{
		"estado desconocido": {"status=CANCELLED", "status"},
		"estado minúsculas":  {"status=pending", "status"},
		"tipo desconocido":   {"service_type=CAR", "service_type"},
		"fecha mal formada":  {"from=17-12-2026", "from"},
		"fecha imposible":    {"to=2027-02-30", "to"},
		"from > to":          {"from=2027-02-01&to=2027-01-01", "to"},
		"page 0":             {"page=0", "page"},
		"limit 101":          {"limit=101", "limit"},
		"limit texto":        {"limit=diez", "limit"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			e := newAdminEnv(t)
			code, out := e.do(t, http.MethodGet, "/api/v1/booking-requests?"+tc.qs, "", e.token)
			if code != 400 || out["error"] != "VALIDATION_ERROR" {
				t.Fatalf("got %d %v", code, out)
			}
			if d, _ := out["details"].(map[string]any); d[tc.field] == nil {
				t.Errorf("details sin %s: %v", tc.field, out["details"])
			}
			if len(e.repo.lists) != 0 {
				t.Errorf("no debe consultar la base con parámetros inválidos")
			}
		})
	}
}

// UNIT-S01 / EF2-AC12
func TestResolveBooking_InvalidInput_400(t *testing.T) {
	cases := map[string]struct{ id, body, field string }{
		"id no UUID":          {"123", `{"status":"CONFIRMED"}`, "id"},
		"estado PENDING":      {bookingID, `{"status":"PENDING"}`, "status"},
		"estado desconocido":  {bookingID, `{"status":"CANCELLED"}`, "status"},
		"sin estado":          {bookingID, `{}`, "status"},
		"estado null":         {bookingID, `{"status":null}`, "status"},
		"propiedad adicional": {bookingID, `{"status":"CONFIRMED","reason":"x"}`, "body"},
		"tipo incorrecto":     {bookingID, `{"status":1}`, "status"},
		"JSON mal formado":    {bookingID, `{"status":`, "body"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			e := newAdminEnv(t)
			code, out := e.do(t, http.MethodPatch, "/api/v1/booking-requests/"+tc.id+"/status", tc.body, e.token)
			if code != 400 || out["error"] != "VALIDATION_ERROR" {
				t.Fatalf("got %d %v", code, out)
			}
			if d, _ := out["details"].(map[string]any); d[tc.field] == nil {
				t.Errorf("details sin %s: %v", tc.field, out["details"])
			}
			if len(e.repo.resolves) != 0 {
				t.Errorf("no debe tocar la base")
			}
		})
	}
}

func TestResolveBooking_Outcomes(t *testing.T) {
	e := newAdminEnv(t)
	code, out := e.do(t, http.MethodPatch, "/api/v1/booking-requests/"+bookingID+"/status", `{"status":"REJECTED"}`, e.token)
	if code != 200 || out["status"] != "REJECTED" || out["id"] != bookingID || out["message"] != "La solicitud fue rechazada correctamente." {
		t.Fatalf("200: %d %v", code, out)
	}
	e.repo.resolve = &models.StatusConflict{Current: "CONFIRMED", Requested: "REJECTED"}
	code, out = e.do(t, http.MethodPatch, "/api/v1/booking-requests/"+bookingID+"/status", `{"status":"REJECTED"}`, e.token)
	d, _ := out["details"].(map[string]any)
	if code != 409 || out["error"] != "INVALID_STATUS_TRANSITION" || d["current_status"] != "CONFIRMED" || d["requested_status"] != "REJECTED" {
		t.Errorf("409: %d %v", code, out)
	}
	e.repo.resolve = models.ErrBookingNotFound
	if code, out = e.do(t, http.MethodPatch, "/api/v1/booking-requests/"+bookingID+"/status", `{"status":"CONFIRMED"}`, e.token); code != 404 || out["error"] != "NOT_FOUND" {
		t.Errorf("404: %d %v", code, out)
	}
	logs := e.logs.String()
	for _, want := range []string{`"result":"success"`, `"result":"conflict"`, `"result":"not_found"`, `"user_id":"` + adminID + `"`, `"booking_id":"` + bookingID + `"`, `"from_status":"CONFIRMED"`} {
		if !strings.Contains(logs, want) {
			t.Errorf("falta %s en el log", want)
		}
	}
	assertNotLogged(t, logs, e.token, "v@example.com")
}
