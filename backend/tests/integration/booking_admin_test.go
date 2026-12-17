// Pruebas de integración de SPEC-EF-02 §4 (F6): bandeja y resolución atómica
// contra PostgreSQL real, a través de la API completa con un ADMIN autenticado.
package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
)

var adminOnce struct {
	sync.Once
	token string
}

// token de un ADMIN creado una sola vez para estas pruebas.
func bookingAdminToken(t *testing.T) string {
	t.Helper()
	adminOnce.Do(func() {
		createAdmin(t, "bandeja@example.com")
		adminOnce.token = adminToken(t, "bandeja@example.com")
	})
	return adminOnce.token
}

// insertBooking crea una solicitud PENDING directamente en la base.
// Las fechas de 2031 aíslan estas filas de las del resto de suites.
func insertBooking(t *testing.T, tour bool, start, created string, contact string) string {
	t.Helper()
	var id string
	q := `INSERT INTO booking_requests (accommodation_id, contact_name, contact_email, contact_phone, start_date, end_date, people_count, observations, created_at)
	      VALUES ($1, $2, 'contacto@example.com', '+58 251 000 0000', $3::date, $3::date + 2, 2, 'Llegamos tarde', $4) RETURNING id::text`
	args := []any{activeAccID, contact, start, created}
	if tour {
		q = `INSERT INTO booking_requests (tour_id, contact_name, contact_email, start_date, people_count, created_at)
		     VALUES ($1, $2, 'contacto@example.com', $3::date, 3, $4) RETURNING id::text`
		args = []any{activeTourID, contact, start, created}
	}
	if err := pool.QueryRow(context.Background(), q, args...).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func adminGet(t *testing.T, path string) (int, map[string]any) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, api.URL+path, nil)
	req.Header.Set("Authorization", "Bearer "+bookingAdminToken(t))
	return doJSON(t, req)
}

func patchStatus(t *testing.T, id, status string) (int, map[string]any) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPatch, api.URL+"/api/v1/booking-requests/"+id+"/status",
		bytes.NewReader([]byte(`{"status":"`+status+`"}`)))
	req.Header.Set("Authorization", "Bearer "+bookingAdminToken(t))
	return doJSON(t, req)
}

func doJSON(t *testing.T, req *http.Request) (int, map[string]any) {
	t.Helper()
	resp, err := http.DefaultClient.Do(req)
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

func dbStatus(t *testing.T, id string) string {
	t.Helper()
	var s string
	if err := pool.QueryRow(context.Background(), `SELECT status FROM booking_requests WHERE id = $1`, id).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}

func ids(out map[string]any) []string {
	var r []string
	for _, it := range out["data"].([]any) {
		r = append(r, it.(map[string]any)["id"].(string))
	}
	return r
}

// INT-B01: campos del listado, incluido el nombre del servicio.
func TestAdminList_Fields(t *testing.T) {
	acc := insertBooking(t, false, "2031-03-10", "2031-01-01T10:00:00Z", "B01 alojamiento")
	tour := insertBooking(t, true, "2031-03-11", "2031-01-01T11:00:00Z", "B01 tour")
	code, out := adminGet(t, "/api/v1/booking-requests?from=2031-03-10&to=2031-03-11")
	if code != 200 {
		t.Fatalf("%d %v", code, out)
	}
	byID := map[string]map[string]any{}
	for _, it := range out["data"].([]any) {
		m := it.(map[string]any)
		byID[m["id"].(string)] = m
	}
	a, tr := byID[acc], byID[tour]
	if a == nil || tr == nil {
		t.Fatalf("faltan filas: %v", out)
	}
	if s := a["service"].(map[string]any); s["type"] != "ACCOMMODATION" || s["id"] != activeAccID || s["name"] != "Hotel Crepúsculo Demo" {
		t.Errorf("servicio alojamiento = %v", s)
	}
	if s := tr["service"].(map[string]any); s["type"] != "TOUR" || s["id"] != activeTourID || s["name"] == "" {
		t.Errorf("servicio tour = %v", s)
	}
	if a["end_date"] != "2031-03-12" || a["contact_phone"] != "+58 251 000 0000" || a["observations"] != "Llegamos tarde" || a["people_count"] != 2.0 || a["status"] != "PENDING" {
		t.Errorf("alojamiento = %v", a)
	}
	if tr["end_date"] != nil || tr["contact_phone"] != nil || tr["observations"] != nil || tr["start_date"] != "2031-03-11" {
		t.Errorf("tour = %v", tr)
	}
}

// INT-B02 / INT-B03: filtros por estado, tipo y fechas (inclusivos sobre start_date).
func TestAdminList_Filters(t *testing.T) {
	a1 := insertBooking(t, false, "2031-05-01", "2031-01-02T10:00:00Z", "B02 a1")
	a2 := insertBooking(t, false, "2031-05-15", "2031-01-02T11:00:00Z", "B02 a2")
	t1 := insertBooking(t, true, "2031-05-31", "2031-01-02T12:00:00Z", "B02 t1")
	execSQL(t, `UPDATE booking_requests SET status = 'CONFIRMED' WHERE id = $1`, a2)

	cases := map[string]struct {
		qs   string
		want []string
	}{
		"rango inclusivo":              {"from=2031-05-01&to=2031-05-31", []string{t1, a2, a1}},
		"solo un día":                  {"from=2031-05-15&to=2031-05-15", []string{a2}},
		"estado PENDING":               {"from=2031-05-01&to=2031-05-31&status=PENDING", []string{t1, a1}},
		"estado CONFIRMED":             {"from=2031-05-01&to=2031-05-31&status=CONFIRMED", []string{a2}},
		"tipo TOUR":                    {"from=2031-05-01&to=2031-05-31&service_type=TOUR", []string{t1}},
		"tipo ACCOMMODATION y PENDING": {"from=2031-05-01&to=2031-05-31&service_type=ACCOMMODATION&status=PENDING", []string{a1}},
		"sin coincidencias":            {"from=2031-05-02&to=2031-05-14", nil},
	}
	for name, tc := range cases {
		code, out := adminGet(t, "/api/v1/booking-requests?"+tc.qs)
		if code != 200 {
			t.Fatalf("%s: %d %v", name, code, out)
		}
		if got := ids(out); fmt.Sprint(got) != fmt.Sprint(tc.want) {
			t.Errorf("%s: %v, se esperaba %v", name, got, tc.want)
		}
		if total := out["pagination"].(map[string]any)["total"].(float64); int(total) != len(tc.want) {
			t.Errorf("%s: total %v", name, total)
		}
	}
}

// INT-B04: orden created_at DESC, id DESC y paginación sin huecos ni repeticiones.
func TestAdminList_OrderAndPagination(t *testing.T) {
	for i := 0; i < 5; i++ {
		// Dos pares con el mismo created_at para probar el desempate por id.
		created := fmt.Sprintf("2031-01-03T10:0%d:00Z", i/2)
		insertBooking(t, false, "2031-07-01", created, fmt.Sprintf("B04 %d", i))
	}
	code, all := adminGet(t, "/api/v1/booking-requests?from=2031-07-01&to=2031-07-01&limit=100")
	if code != 200 {
		t.Fatal(code)
	}
	got := ids(all)
	var check []string
	rows, err := pool.Query(context.Background(), `SELECT id::text FROM booking_requests WHERE start_date = '2031-07-01' ORDER BY created_at DESC, id DESC`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var id string
		_ = rows.Scan(&id)
		check = append(check, id)
	}
	if fmt.Sprint(got) != fmt.Sprint(check) || len(got) != 5 {
		t.Fatalf("orden %v, se esperaba %v", got, check)
	}
	var paged []string
	for page := 1; page <= 3; page++ {
		_, out := adminGet(t, fmt.Sprintf("/api/v1/booking-requests?from=2031-07-01&to=2031-07-01&limit=2&page=%d", page))
		p := out["pagination"].(map[string]any)
		if p["total"] != 5.0 || p["total_pages"] != 3.0 {
			t.Errorf("paginación %v", p)
		}
		paged = append(paged, ids(out)...)
	}
	if fmt.Sprint(paged) != fmt.Sprint(got) {
		t.Errorf("páginas %v != %v", paged, got)
	}
	if _, out := adminGet(t, "/api/v1/booking-requests?from=2031-07-01&to=2031-07-01&limit=2&page=99"); len(out["data"].([]any)) != 0 {
		t.Errorf("página fuera de rango debería ir vacía")
	}
}

// INT-S01, INT-S02, INT-S03: transiciones persistidas y 409 sin cambios en la fila.
func TestResolve_TransitionsAndConflict(t *testing.T) {
	c := insertBooking(t, false, "2031-09-01", "2031-01-04T10:00:00Z", "S01")
	r := insertBooking(t, true, "2031-09-02", "2031-01-04T10:00:00Z", "S02")
	if code, out := patchStatus(t, c, "CONFIRMED"); code != 200 || out["status"] != "CONFIRMED" {
		t.Fatalf("S01: %d %v", code, out)
	}
	if dbStatus(t, c) != "CONFIRMED" {
		t.Error("S01 no persistió")
	}
	if code, out := patchStatus(t, r, "REJECTED"); code != 200 || out["status"] != "REJECTED" {
		t.Fatalf("S02: %d %v", code, out)
	}
	if dbStatus(t, r) != "REJECTED" {
		t.Error("S02 no persistió")
	}
	for _, tc := range [][3]string{{c, "REJECTED", "CONFIRMED"}, {c, "CONFIRMED", "CONFIRMED"}, {r, "CONFIRMED", "REJECTED"}} {
		code, out := patchStatus(t, tc[0], tc[1])
		d, _ := out["details"].(map[string]any)
		if code != 409 || out["error"] != "INVALID_STATUS_TRANSITION" || d["current_status"] != tc[2] || d["requested_status"] != tc[1] {
			t.Errorf("S03 %v: %d %v", tc, code, out)
		}
		if dbStatus(t, tc[0]) != tc[2] {
			t.Errorf("S03: la fila cambió")
		}
	}
}

// INT-S04: 10 resoluciones simultáneas de la misma solicitud → exactamente una 200.
func TestResolve_ConcurrentExactlyOneWins(t *testing.T) {
	for round := 0; round < 5; round++ {
		id := insertBooking(t, false, "2031-10-01", "2031-01-05T10:00:00Z", fmt.Sprintf("S04 %d", round))
		tok := bookingAdminToken(t)
		var wg sync.WaitGroup
		start := make(chan struct{})
		codes := make([]int, 10)
		winners := make([]string, 10)
		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				status := []string{"CONFIRMED", "REJECTED"}[i%2]
				req, _ := http.NewRequest(http.MethodPatch, api.URL+"/api/v1/booking-requests/"+id+"/status", strings.NewReader(`{"status":"`+status+`"}`))
				req.Header.Set("Authorization", "Bearer "+tok)
				<-start
				resp, err := http.DefaultClient.Do(req)
				if err != nil {
					return
				}
				resp.Body.Close()
				codes[i] = resp.StatusCode
				winners[i] = status
			}(i)
		}
		close(start)
		wg.Wait()
		ok, conflict := 0, 0
		var won string
		for i, c := range codes {
			switch c {
			case 200:
				ok++
				won = winners[i]
			case 409:
				conflict++
			}
		}
		if ok != 1 || conflict != 9 {
			t.Fatalf("ronda %d: %d×200 y %d×409 (códigos %v)", round, ok, conflict, codes)
		}
		if got := dbStatus(t, id); got != won {
			t.Errorf("ronda %d: la base tiene %s y ganó %s", round, got, won)
		}
	}
}

// INT-S05
func TestResolve_NotFound(t *testing.T) {
	if code, out := patchStatus(t, "00000000-0000-4000-8000-000000000000", "CONFIRMED"); code != 404 || out["error"] != "NOT_FOUND" {
		t.Errorf("%d %v", code, out)
	}
}

// Seguridad: sin token no se leen datos personales ni se resuelve nada.
func TestAdminEndpoints_NoTokenNoData(t *testing.T) {
	id := insertBooking(t, false, "2031-11-01", "2031-01-06T10:00:00Z", "SEC")
	resp, err := http.Get(api.URL + "/api/v1/booking-requests")
	if err != nil {
		t.Fatal(err)
	}
	var body bytes.Buffer
	_, _ = body.ReadFrom(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 401 || strings.Contains(body.String(), "contacto@example.com") {
		t.Errorf("GET sin token: %d %s", resp.StatusCode, body.String())
	}
	req, _ := http.NewRequest(http.MethodPatch, api.URL+"/api/v1/booking-requests/"+id+"/status", strings.NewReader(`{"status":"CONFIRMED"}`))
	if code, _ := doJSON(t, req); code != 401 || dbStatus(t, id) != "PENDING" {
		t.Errorf("PATCH sin token: %d, estado %s", code, dbStatus(t, id))
	}
}

// INT-LOG01 (parte de F6): la resolución queda registrada sin datos de contacto.
func TestResolveLogging(t *testing.T) {
	id := insertBooking(t, false, "2031-12-01", "2031-01-07T10:00:00Z", "Nombre Privado LOG")
	tok := bookingAdminToken(t)
	mark := apiLogs.mark()
	patchStatus(t, id, "CONFIRMED")
	patchStatus(t, id, "REJECTED")
	logs := apiLogs.since(mark)
	for _, want := range []string{`"event":"booking.resolve","result":"success"`, `"event":"booking.resolve","result":"conflict"`, `"booking_id":"` + id + `"`, `"requested_status":"REJECTED"`, `"from_status":"CONFIRMED"`, `"user_id":"`} {
		if !strings.Contains(logs, want) {
			t.Errorf("falta %s en el log:\n%s", want, logs)
		}
	}
	for _, banned := range []string{tok, "Nombre Privado LOG", "contacto@example.com", "Llegamos tarde", "+58 251"} {
		if strings.Contains(logs, banned) {
			t.Errorf("el log contiene %q", banned)
		}
	}
}
