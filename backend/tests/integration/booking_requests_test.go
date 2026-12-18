// Pruebas de integración SPEC-E2-01: API real (Chi + Service + Repository)
// contra PostgreSQL real. Requiere TEST_DATABASE_URL apuntando a una base cuyo
// nombre termine en "_test": la prueba la RECREA desde cero en cada ejecución.
package integration

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/app"
	"log/slog"
)

const (
	activeAccID   = "8f7a2e41-1c99-4fd0-9b2c-87d9b10a6e13"
	inactiveAccID = "5e6f7a8b-9c0d-4e1f-8a2b-3c4d5e6f7a8b"
	activeTourID  = "a2b4569c-15d3-49c7-b6fa-980c35e0ab12"
)

var (
	pool *pgxpool.Pool
	api  *httptest.Server
	// authSecret se genera en cada ejecución; nunca se versiona (D-EF-15).
	authSecret = make([]byte, 48)
	// apiLogs captura el log JSON de la API para INT-LOG01 (D-EF-14).
	apiLogs = &logBuffer{}
)

func TestMain(m *testing.M) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		fmt.Println("SKIP: TEST_DATABASE_URL no definida (ver .env.example y `make test-integration`)")
		os.Exit(0)
	}
	ctx := context.Background()
	if err := recreateDatabase(ctx, dsn); err != nil {
		fmt.Println("setup:", err)
		os.Exit(1)
	}
	var err error
	if pool, err = pgxpool.New(ctx, dsn); err != nil {
		fmt.Println("setup:", err)
		os.Exit(1)
	}
	if err := applySQLDir(ctx, "../../../database/migrations", "*.up.sql"); err != nil {
		fmt.Println("migrations:", err)
		os.Exit(1)
	}
	if err := applySQLDir(ctx, "../../../database/seeds", "*.sql"); err != nil {
		fmt.Println("seeds:", err)
		os.Exit(1)
	}
	if _, err := rand.Read(authSecret); err != nil {
		fmt.Println("setup:", err)
		os.Exit(1)
	}
	handler, err := app.NewHandler(pool, app.Options{AuthSecret: authSecret, Logger: slog.New(slog.NewJSONHandler(apiLogs, nil))})
	if err != nil {
		fmt.Println("setup:", err)
		os.Exit(1)
	}
	api = httptest.NewServer(handler)

	code := m.Run()
	api.Close()
	pool.Close()
	os.Exit(code)
}

// recreateDatabase conecta a la base "postgres" del mismo servidor y recrea la de prueba.
func recreateDatabase(ctx context.Context, dsn string) error {
	u, err := url.Parse(dsn)
	if err != nil {
		return err
	}
	name := strings.TrimPrefix(u.Path, "/")
	if !strings.HasSuffix(name, "_test") {
		return fmt.Errorf("por seguridad, la base de prueba debe terminar en _test (recibido %q)", name)
	}
	admin := *u
	admin.Path = "/postgres"
	conn, err := pgx.Connect(ctx, admin.String())
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	ident := pgx.Identifier{name}.Sanitize()
	if _, err := conn.Exec(ctx, "DROP DATABASE IF EXISTS "+ident+" WITH (FORCE)"); err != nil {
		return err
	}
	_, err = conn.Exec(ctx, "CREATE DATABASE "+ident)
	return err
}

func applySQLDir(ctx context.Context, dir, pattern string) error {
	files, err := filepath.Glob(filepath.Join(dir, pattern))
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no hay archivos %s en %s", pattern, dir)
	}
	sort.Strings(files)
	for _, f := range files {
		sql, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		if _, err := pool.Exec(ctx, string(sql)); err != nil {
			return fmt.Errorf("%s: %w", filepath.Base(f), err)
		}
	}
	return nil
}

func postBooking(t *testing.T, body string) (int, map[string]any) {
	t.Helper()
	resp, err := http.Post(api.URL+"/api/v1/booking-requests", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, out
}

func countBookings(t *testing.T) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM booking_requests").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// E2-AC01
func TestListAccommodations_ReturnsOnlyActive(t *testing.T) {
	resp, err := http.Get(api.URL + "/api/v1/accommodations")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var out struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if len(out.Data) != 2 {
		t.Fatalf("se esperaban 2 alojamientos activos del seed, hubo %d: %+v", len(out.Data), out.Data)
	}
	// Schema AccommodationSummary de openapi.yaml: exactamente estos campos públicos
	// (no se exponen contact, coordenadas ni is_active). SPEC-EF-04 §4.1 añadió los
	// campos del directorio; tampoco se exponen slug ni booking_authorization_ref.
	want := []string{"accommodation_type", "address", "description", "id", "is_demo", "listing_mode",
		"locality", "name", "official_url", "verification_method", "verified_at", "zone"}
	for _, a := range out.Data {
		got := make([]string, 0, len(a))
		for k := range a {
			got = append(got, k)
		}
		sort.Strings(got)
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Fatalf("campos = %v, se esperaban %v", got, want)
		}
		if a["id"] == inactiveAccID {
			t.Fatal("el alojamiento inactivo no debe listarse")
		}
		// D-EF-21: los datos demo se identifican y siguen admitiendo solicitudes.
		if a["is_demo"] != true || a["listing_mode"] != "SOLICITUD_HABILITADA" {
			t.Fatalf("alojamiento demo mal marcado: %v", a)
		}
	}
}

// E2-AC04, E2-AC05: la solicitud válida queda persistida en PENDING con los datos enviados.
func TestCreateAccommodationBooking_PersistsPending(t *testing.T) {
	before := countBookings(t)
	status, out := postBooking(t, `{
		"accommodation_id": "`+activeAccID+`",
		"contact_name": "María González",
		"contact_email": "maria@example.com",
		"contact_phone": "+58 251 0000000",
		"start_date": "2026-12-15",
		"end_date": "2026-12-18",
		"people_count": 2,
		"observations": "Llegada tarde"}`)
	if status != http.StatusCreated {
		t.Fatalf("status = %d, body = %v", status, out)
	}
	if out["status"] != "PENDING" {
		t.Fatalf("status de la respuesta = %v", out["status"])
	}
	id, _ := out["id"].(string)

	var (
		accID, tourID               *string
		name, email, phone, obs, st string
		start, end                  string
		people                      int
	)
	err := pool.QueryRow(context.Background(), `
		SELECT accommodation_id::text, tour_id::text, contact_name, contact_email,
		       contact_phone, observations, status, start_date::text, end_date::text, people_count
		FROM booking_requests WHERE id = $1`, id).
		Scan(&accID, &tourID, &name, &email, &phone, &obs, &st, &start, &end, &people)
	if err != nil {
		t.Fatalf("la solicitud %s no está en la base: %v", id, err)
	}
	if st != "PENDING" || accID == nil || *accID != activeAccID || tourID != nil {
		t.Fatalf("fila incorrecta: status=%s acc=%v tour=%v", st, accID, tourID)
	}
	if name != "María González" || email != "maria@example.com" || phone != "+58 251 0000000" ||
		obs != "Llegada tarde" || start != "2026-12-15" || end != "2026-12-18" || people != 2 {
		t.Fatalf("datos persistidos distintos de los enviados")
	}
	if got := countBookings(t); got != before+1 {
		t.Fatalf("filas: antes %d, después %d", before, got)
	}
}

// HU-002-S02: tour válido, sin fecha de salida.
func TestCreateTourBooking_PersistsPendingWithoutEndDate(t *testing.T) {
	status, out := postBooking(t, `{"tour_id":"`+activeTourID+`","contact_name":"Carlos Pérez",
		"contact_email":"carlos@example.com","start_date":"2026-12-16","people_count":3}`)
	if status != http.StatusCreated {
		t.Fatalf("status = %d, body = %v", status, out)
	}
	var endNull bool
	var st string
	if err := pool.QueryRow(context.Background(),
		"SELECT end_date IS NULL, status FROM booking_requests WHERE id = $1", out["id"]).Scan(&endNull, &st); err != nil {
		t.Fatal(err)
	}
	if !endNull || st != "PENDING" {
		t.Fatalf("end_date nulo = %v, status = %s", endNull, st)
	}
}

// E2-AC06, E2-AC07: las solicitudes rechazadas no dejan filas.
func TestRejectedBookings_AreNotPersisted(t *testing.T) {
	cases := []struct {
		name, body string
		wantStatus int
	}{
		{"salida no posterior", `{"accommodation_id":"` + activeAccID + `","contact_name":"A","contact_email":"a@example.com","start_date":"2026-12-15","end_date":"2026-12-15","people_count":1}`, 400},
		{"personas cero", `{"accommodation_id":"` + activeAccID + `","contact_name":"A","contact_email":"a@example.com","start_date":"2026-12-15","end_date":"2026-12-16","people_count":0}`, 400},
		{"alojamiento inactivo", `{"accommodation_id":"` + inactiveAccID + `","contact_name":"A","contact_email":"a@example.com","start_date":"2026-12-15","end_date":"2026-12-16","people_count":1}`, 404},
		{"alojamiento inexistente", `{"accommodation_id":"00000000-0000-4000-8000-000000000000","contact_name":"A","contact_email":"a@example.com","start_date":"2026-12-15","end_date":"2026-12-16","people_count":1}`, 404},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := countBookings(t)
			status, out := postBooking(t, tc.body)
			if status != tc.wantStatus {
				t.Fatalf("status = %d, body = %v", status, out)
			}
			if got := countBookings(t); got != before {
				t.Fatalf("se persistió una solicitud rechazada (antes %d, después %d)", before, got)
			}
		})
	}
}

// DC-10 / DC-12: PostgreSQL rechaza filas incoherentes aunque se salte el Service.
func TestDatabaseConstraints_RejectInconsistentRows(t *testing.T) {
	stmts := map[string]string{
		"ambos servicios":     `INSERT INTO booking_requests (accommodation_id, tour_id, contact_name, contact_email, start_date, end_date, people_count) VALUES ('` + activeAccID + `','` + activeTourID + `','A','a@example.com','2026-12-15','2026-12-16',1)`,
		"alojamiento sin fin": `INSERT INTO booking_requests (accommodation_id, contact_name, contact_email, start_date, people_count) VALUES ('` + activeAccID + `','A','a@example.com','2026-12-15',1)`,
		"tour con fin":        `INSERT INTO booking_requests (tour_id, contact_name, contact_email, start_date, end_date, people_count) VALUES ('` + activeTourID + `','A','a@example.com','2026-12-15','2026-12-16',1)`,
		"estado inválido":     `INSERT INTO booking_requests (tour_id, contact_name, contact_email, start_date, people_count, status) VALUES ('` + activeTourID + `','A','a@example.com','2026-12-15',1,'PAID')`,
	}
	for name, sql := range stmts {
		t.Run(name, func(t *testing.T) {
			if _, err := pool.Exec(context.Background(), sql); err == nil {
				t.Fatal("PostgreSQL aceptó una fila que viola las restricciones")
			}
		})
	}
}
