// Pruebas de integración de SPEC-EF-04: directorio de alojamientos reales contra
// PostgreSQL real. Cada prueba deja la base como la encontró (t.Cleanup): solo
// quedan los datos demo, que usan las demás pruebas.
package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/directory"
)

const dataDir = "../../../database/data"

// inTx ejecuta fn en una transacción y la confirma (lo que hace el comando con -apply).
func inTx(t *testing.T, fn func(tx pgx.Tx) error) {
	t.Helper()
	ctx := context.Background()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	if err := fn(tx); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
}

// cleanDirectory borra todo lo que no es demo: candidatos y alojamientos reales.
func cleanDirectory(t *testing.T) {
	t.Helper()
	execSQL(t, `DELETE FROM accommodation_candidates`)
	execSQL(t, `DELETE FROM booking_requests WHERE accommodation_id IN (SELECT id FROM accommodations WHERE NOT is_demo)`)
	execSQL(t, `DELETE FROM accommodations WHERE NOT is_demo`)
}

func listAccommodations(t *testing.T, query string) []map[string]any {
	t.Helper()
	resp, err := http.Get(api.URL + "/api/v1/accommodations" + query)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s → %d", query, resp.StatusCode)
	}
	var out struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	return out.Data
}

func accNames(items []map[string]any) []string {
	out := []string{}
	for _, a := range items {
		out = append(out, a["name"].(string))
	}
	sort.Strings(out)
	return out
}

func loadCandidates(t *testing.T, path string) ([]directory.Candidate, []directory.Rejection) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	c, r, err := directory.ParseCandidates(f)
	if err != nil {
		t.Fatal(err)
	}
	return c, r
}

func loadDecisions(t *testing.T, csv string) []directory.Decision {
	t.Helper()
	ds, err := directory.ParseDecisions(strings.NewReader(csv), time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	return ds
}

func bookingBody(id string) string {
	return `{"accommodation_id":"` + id + `","contact_name":"Visitante","contact_email":"v@example.com",` +
		`"start_date":"2027-01-10","end_date":"2027-01-12","people_count":2}`
}

// INT-D01 (EF4-AC02, AC04, AC05, AC06, AC07): recorrido completo con los archivos
// versionados reales: importar (x2), revisar, promover (x2), listar y rechazar solicitudes.
func TestDirectoryFlow_VersionedData(t *testing.T) {
	cleanDirectory(t)
	t.Cleanup(func() { cleanDirectory(t) })
	ctx := context.Background()

	cands, rej := loadCandidates(t, filepath.Join(dataDir, "accommodation-candidates.csv"))
	if len(rej) != 0 {
		t.Fatalf("el inventario saneado no debería tener rechazos: %+v", rej)
	}
	var first, second directory.ImportReport
	inTx(t, func(tx pgx.Tx) (err error) { first, err = directory.Import(ctx, tx, cands, rej, "test"); return })
	inTx(t, func(tx pgx.Tx) (err error) { second, err = directory.Import(ctx, tx, cands, rej, "test"); return })
	if first.New != len(cands) {
		t.Fatalf("primera importación: %d nuevas de %d", first.New, len(cands))
	}
	// Idempotencia: ninguna fila nueva ni cambiada; las que están en revisión no se tocan.
	if second.New != 0 || second.Updated != 0 || second.Unchanged+second.Frozen != len(cands) {
		t.Fatalf("segunda importación no idempotente: %+v", second)
	}
	var total int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM accommodation_candidates`).Scan(&total); err != nil || total != len(cands) {
		t.Fatalf("candidatos = %d (%v), se esperaban %d", total, err, len(cands))
	}
	// D-EF-23: los parecidos y el homónimo del demo van a revisión, nunca se fusionan.
	var review int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM accommodation_candidates WHERE status = 'EN_REVISION'`).Scan(&review)
	if review == 0 {
		t.Fatal("se esperaban candidatos EN_REVISION por posibles coincidencias")
	}
	var demoCollision bool
	_ = pool.QueryRow(ctx, `SELECT collision_note LIKE '%alojamiento demo «Hotel Crepúsculo Demo»%'
		FROM accommodation_candidates WHERE name = 'Hotel Crepúsculo'`).Scan(&demoCollision)
	if !demoCollision {
		t.Fatal("Hotel Crepúsculo debe marcarse como posible coincidencia con el demo")
	}
	// Los candidatos nunca aparecen en la API pública (D-EF-18).
	if got := accNames(listAccommodations(t, "")); strings.Join(got, ",") != "Hotel Crepúsculo Demo,Posada Cardenalito Demo" {
		t.Fatalf("antes de promover, la API lista %v", got)
	}

	raw, err := os.ReadFile(filepath.Join(dataDir, "accommodation-verification.csv"))
	if err != nil {
		t.Fatal(err)
	}
	decisions := loadDecisions(t, string(raw))
	var rev directory.ReviewReport
	inTx(t, func(tx pgx.Tx) (err error) { rev, err = directory.ApplyDecisions(ctx, tx, decisions); return })
	if len(rev.Missing) != 0 || len(rev.Refused) != 0 {
		t.Fatalf("decisiones no aplicadas: %+v", rev)
	}
	verified := rev.Applied[directory.StatusVerified]

	var p1, p2 directory.PromoteReport
	inTx(t, func(tx pgx.Tx) (err error) { p1, err = directory.Promote(ctx, tx); return })
	inTx(t, func(tx pgx.Tx) (err error) { p2, err = directory.Promote(ctx, tx); return })
	if p1.Promoted != verified || verified == 0 || len(p1.Conflicts) != 0 {
		t.Fatalf("promoción: %+v (verificados %d)", p1, verified)
	}
	if p2.Promoted != 0 || p2.Unchanged != verified {
		t.Fatalf("segunda promoción no idempotente: %+v", p2)
	}

	dir := listAccommodations(t, "?listing_mode=DIRECTORIO")
	if len(dir) != verified {
		t.Fatalf("directorio = %d, promovidos %d", len(dir), verified)
	}
	for _, a := range dir {
		if a["is_demo"] != false || a["official_url"] == nil || a["verified_at"] == nil || a["description"] != nil || a["address"] != nil {
			t.Fatalf("ficha de directorio incorrecta: %v", a)
		}
		if _, leak := a["slug"]; leak {
			t.Fatal("slug no forma parte del contrato público")
		}
		// EF4-AC07: un alojamiento de directorio no admite solicitudes y no deja filas.
		before := countBookings(t)
		if status, out := postBooking(t, bookingBody(a["id"].(string))); status != http.StatusNotFound || out["error"] != "SERVICE_NOT_AVAILABLE" {
			t.Fatalf("POST a %s → %d %v", a["name"], status, out)
		}
		if countBookings(t) != before {
			t.Fatal("se persistió una solicitud a un alojamiento de directorio")
		}
	}
	// Revisión de calidad 2026-12-18 (§6, criterio 5): solo se publican los que tienen
	// evidencia independiente de operación. Un PENDIENTE nunca se publica.
	if got := strings.Join(accNames(dir), ","); got != "Biotel Suites,Hotel Trinitarias Suites,Lidotel Barquisimeto" {
		t.Fatalf("directorio publicado = %s", got)
	}
	for _, n := range accNames(listAccommodations(t, "")) {
		switch n {
		case "Hotel Tiffany", "Hotel Los Leones", "Hotel Jirahara", "Hotel Crepúsculo", "Hotel Aeropuerto", "Posada Aeropuerto del Este":
			t.Fatalf("%s está pendiente y no debe publicarse", n)
		}
	}
	var noOp int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM accommodation_candidates WHERE status IN ('VERIFICADO', 'PROMOVIDO')
		AND (operation_url IS NULL OR operation_date IS NULL)`).Scan(&noOp)
	if noOp != 0 {
		t.Fatalf("%d publicados sin evidencia de operación", noOp)
	}
	// Filtros (§4.1).
	if got := listAccommodations(t, "?locality=barquisimeto&listing_mode=DIRECTORIO"); len(got) != verified {
		t.Fatalf("filtro de localidad sin distinguir mayúsculas: %d", len(got))
	}
	for _, a := range listAccommodations(t, "?type=POSADA") {
		if a["accommodation_type"] != "POSADA" {
			t.Fatalf("filtro de tipo: %v", a)
		}
	}
	if got := listAccommodations(t, "?locality=Carora"); len(got) != 0 {
		t.Fatalf("localidad sin resultados debe devolver []: %v", got)
	}

	// Reimportar tras las decisiones: nada vuelve a CANDIDATO (§5.3).
	var third directory.ImportReport
	inTx(t, func(tx pgx.Tx) (err error) { third, err = directory.Import(ctx, tx, cands, rej, "test"); return })
	if third.Frozen != len(cands) || third.Updated != 0 {
		t.Fatalf("la reimportación tocó decisiones humanas: %+v", third)
	}
	var promoted int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM accommodation_candidates WHERE status = 'PROMOVIDO'`).Scan(&promoted)
	if promoted != verified {
		t.Fatalf("promovidos tras reimportar = %d", promoted)
	}
}

// INT-D02 (EF4-AC04, AC05): una colisión sin resolver bloquea la verificación;
// una reimportación con cambios no toca a los candidatos con decisión.
func TestDirectoryReview_CollisionAndHumanDecisions(t *testing.T) {
	cleanDirectory(t)
	t.Cleanup(func() { cleanDirectory(t) })
	ctx := context.Background()
	csv := "nombre,tipo,localidad,zona,url_fuente,tipo_fuente,notas\n" +
		"Hotel Prueba Norte,hotel,Barquisimeto,Zona A,https://norte.example/,SITIO_OFICIAL,\n" +
		"Posada Prueba Norte,posada,Barquisimeto,,,,\n" +
		"Hotel Prueba Sur,hotel,Cabudare,Zona B,,,\n"
	cands, rej, err := directory.ParseCandidates(strings.NewReader(csv))
	if err != nil {
		t.Fatal(err)
	}
	inTx(t, func(tx pgx.Tx) error { _, err := directory.Import(ctx, tx, cands, rej, "fixture"); return err })

	today := time.Now().UTC().Format(time.DateOnly)
	header := "nombre,tipo,localidad,estado,url_oficial,fecha_verificacion,metodo,zona_verificada,evidencia,resolucion_colision,motivo,url_operacion,fecha_operacion\n"
	op := ",https://prensa.example/nota," + today
	unresolved := header + "Hotel Prueba Norte,hotel,Barquisimeto,VERIFICADO,https://norte.example/," + today + ",SITIO_OFICIAL,Zona A,evidencia de prueba,," + op + "\n"
	var rev directory.ReviewReport
	inTx(t, func(tx pgx.Tx) (err error) {
		rev, err = directory.ApplyDecisions(ctx, tx, loadDecisions(t, unresolved))
		return
	})
	if len(rev.Refused) != 1 {
		t.Fatalf("una colisión sin resolver debe bloquear la verificación: %+v", rev)
	}

	resolved := header +
		"Hotel Prueba Norte,hotel,Barquisimeto,VERIFICADO,https://norte.example/," + today + ",SITIO_OFICIAL,Zona A,evidencia de prueba,Son establecimientos distintos," + op + "\n" +
		"Hotel Prueba Sur,hotel,Cabudare,PENDIENTE,,,,,,,Sin fuente oficial\n"
	inTx(t, func(tx pgx.Tx) (err error) {
		rev, err = directory.ApplyDecisions(ctx, tx, loadDecisions(t, resolved))
		return
	})
	if rev.Applied["VERIFICADO"] != 1 || rev.Applied["PENDIENTE"] != 1 {
		t.Fatalf("decisiones aplicadas: %+v", rev)
	}

	// La reimportación con otra zona no cambia candidatos con decisión.
	changed := strings.Replace(csv, "Zona B", "Zona Cambiada", 1)
	cands2, _, _ := directory.ParseCandidates(strings.NewReader(changed))
	var imp directory.ImportReport
	inTx(t, func(tx pgx.Tx) (err error) { imp, err = directory.Import(ctx, tx, cands2, nil, "fixture"); return })
	var zone, status string
	_ = pool.QueryRow(ctx, `SELECT zone, status FROM accommodation_candidates WHERE name = 'Hotel Prueba Sur'`).Scan(&zone, &status)
	if zone != "Zona B" || status != "PENDIENTE" || imp.Updated != 0 {
		t.Fatalf("la reimportación cambió una decisión humana: zona=%s estado=%s %+v", zone, status, imp)
	}

	// Un promovido que pasa a PENDIENTE se retira: sale de la API, su ficha se borra
	// y el candidato conserva el motivo (§9). Volver a verificarlo lo republica.
	inTx(t, func(tx pgx.Tx) error { _, err := directory.Promote(ctx, tx); return err })
	if !strings.Contains(strings.Join(accNames(listAccommodations(t, "")), ","), "Hotel Prueba Norte") {
		t.Fatal("el promovido debía estar publicado")
	}
	back := header + "Hotel Prueba Norte,hotel,Barquisimeto,PENDIENTE,https://norte.example/,,,,,Son establecimientos distintos,sin evidencia de operación,,\n"
	inTx(t, func(tx pgx.Tx) (err error) {
		rev, err = directory.ApplyDecisions(ctx, tx, loadDecisions(t, back))
		return
	})
	if len(rev.Withdrawn) != 1 || len(rev.Refused) != 0 {
		t.Fatalf("el promovido debía retirarse: %+v", rev)
	}
	var st string
	var accID *string
	var left int
	_ = pool.QueryRow(ctx, `SELECT status, accommodation_id::text FROM accommodation_candidates WHERE name = 'Hotel Prueba Norte'`).Scan(&st, &accID)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM accommodations WHERE name = 'Hotel Prueba Norte'`).Scan(&left)
	if st != "PENDIENTE" || accID != nil || left != 0 {
		t.Fatalf("retirada incompleta: estado=%s alojamiento=%v filas=%d", st, accID, left)
	}
	if strings.Contains(strings.Join(accNames(listAccommodations(t, "")), ","), "Hotel Prueba Norte") {
		t.Fatal("un retirado no debe seguir en la API")
	}
	inTx(t, func(tx pgx.Tx) error {
		if _, err := directory.ApplyDecisions(ctx, tx, loadDecisions(t, resolved)); err != nil {
			return err
		}
		_, err := directory.Promote(ctx, tx)
		return err
	})
	if !strings.Contains(strings.Join(accNames(listAccommodations(t, "")), ","), "Hotel Prueba Norte") {
		t.Fatal("reverificado con evidencia, debía volver a publicarse")
	}

	// Un real con solicitudes autorizadas no se retira por archivo: la baja es manual.
	execSQL(t, `UPDATE accommodations SET listing_mode = 'SOLICITUD_HABILITADA', booking_authorization_ref = 'Autorización ficticia de prueba'
		WHERE name = 'Hotel Prueba Norte'`)
	inTx(t, func(tx pgx.Tx) (err error) {
		rev, err = directory.ApplyDecisions(ctx, tx, loadDecisions(t, back))
		return
	})
	if len(rev.Refused) != 1 || len(rev.Withdrawn) != 0 {
		t.Fatalf("un real con solicitudes autorizadas no debe retirarse por archivo: %+v", rev)
	}
}

// INT-D03 (EF4-AC08): la base impone las reglas aunque se salte el comando.
func TestDirectoryConstraints(t *testing.T) {
	cleanDirectory(t)
	t.Cleanup(func() { cleanDirectory(t) })
	cols := `(name, accommodation_type, slug, listing_mode, is_demo, official_url, source_url, verified_at, verification_method`
	ok := `'https://x.example/', 'https://x.example/', CURRENT_DATE, 'SITIO_OFICIAL'`
	stmts := map[string]string{
		"real con solicitudes sin autorización":           `INSERT INTO accommodations ` + cols + `) VALUES ('A', 'HOTEL', 'a', 'SOLICITUD_HABILITADA', FALSE, ` + ok + `)`,
		"real con modo por defecto":                       `INSERT INTO accommodations (name, accommodation_type, slug, official_url, source_url, verified_at, verification_method) VALUES ('A', 'HOTEL', 'a', ` + ok + `)`,
		"directorio sin URL oficial":                      `INSERT INTO accommodations (name, accommodation_type, listing_mode, is_demo) VALUES ('A', 'HOTEL', 'DIRECTORIO', TRUE)`,
		"real sin verificación":                           `INSERT INTO accommodations (name, accommodation_type, slug, listing_mode, official_url) VALUES ('A', 'HOTEL', 'a', 'DIRECTORIO', 'https://x.example/')`,
		"modalidad desconocida":                           `INSERT INTO accommodations ` + cols + `) VALUES ('A', 'HOTEL', 'a', 'PUBLICO', FALSE, ` + ok + `)`,
		"URL no http":                                     `INSERT INTO accommodations ` + cols + `) VALUES ('A', 'HOTEL', 'a', 'DIRECTORIO', FALSE, 'ftp://x', 'https://x.example/', CURRENT_DATE, 'SITIO_OFICIAL')`,
		"método desconocido":                              `INSERT INTO accommodations ` + cols + `) VALUES ('A', 'HOTEL', 'a', 'DIRECTORIO', FALSE, 'https://x.example/', 'https://x.example/', CURRENT_DATE, 'INSTAGRAM')`,
		"candidato verificado sin evidencia":              `INSERT INTO accommodation_candidates (dedupe_key, name, accommodation_type, locality, source_kind, status, official_url, verified_at, verification_method, import_batch) VALUES ('k', 'A', 'HOTEL', 'B', 'OTRO', 'VERIFICADO', 'https://x.example/', CURRENT_DATE, 'SITIO_OFICIAL', 't')`,
		"candidato pendiente sin motivo":                  `INSERT INTO accommodation_candidates (dedupe_key, name, accommodation_type, locality, source_kind, status, import_batch) VALUES ('k', 'A', 'HOTEL', 'B', 'OTRO', 'PENDIENTE', 't')`,
		"candidato promovido sin alojamiento":             `INSERT INTO accommodation_candidates (dedupe_key, name, accommodation_type, locality, source_kind, status, official_url, verified_at, verification_method, evidence, import_batch) VALUES ('k', 'A', 'HOTEL', 'B', 'OTRO', 'PROMOVIDO', 'https://x.example/', CURRENT_DATE, 'SITIO_OFICIAL', 'e', 't')`,
		"candidato verificado sin evidencia de operación": `INSERT INTO accommodation_candidates (dedupe_key, name, accommodation_type, locality, source_kind, status, official_url, verified_at, verification_method, evidence, import_batch) VALUES ('k', 'A', 'HOTEL', 'B', 'OTRO', 'VERIFICADO', 'https://x.example/', CURRENT_DATE, 'SITIO_OFICIAL', 'e', 't')`,
		"candidato con evidencia de operación http":       `INSERT INTO accommodation_candidates (dedupe_key, name, accommodation_type, locality, source_kind, operation_url, import_batch) VALUES ('k', 'A', 'HOTEL', 'B', 'OTRO', 'http://prensa.example/', 't')`,
		"candidato con URL oficial http":                  `INSERT INTO accommodation_candidates (dedupe_key, name, accommodation_type, locality, source_kind, official_url, import_batch) VALUES ('k', 'A', 'HOTEL', 'B', 'OTRO', 'http://x.example/', 't')`,
	}
	for name, sql := range stmts {
		t.Run(name, func(t *testing.T) {
			if _, err := pool.Exec(context.Background(), sql); err == nil {
				t.Fatal("PostgreSQL aceptó una fila que viola SPEC-EF-04 §3")
			}
		})
	}
	// Caso válido de control: un real de directorio completo sí entra.
	execSQL(t, `INSERT INTO accommodations `+cols+`) VALUES ('Control', 'APARTAHOTEL', 'control', 'DIRECTORIO', FALSE, `+ok+`)`)
}

// INT-D04 (EF4-AC09, D-EF-22): vencimiento de 12 meses y solicitudes con autorización documentada.
func TestDirectory_ExpiredVerificationAndAuthorizedBooking(t *testing.T) {
	cleanDirectory(t)
	t.Cleanup(func() { cleanDirectory(t) })
	ctx := context.Background()
	insert := func(name, slug, mode string, verified string, auth *string) string {
		var id string
		if err := pool.QueryRow(ctx, `INSERT INTO accommodations
			(name, accommodation_type, slug, listing_mode, is_demo, official_url, source_url, verified_at, verification_method, booking_authorization_ref)
			VALUES ($1, 'POSADA', $2, $3, FALSE, 'https://x.example/', 'https://x.example/', $4::date, 'CONTACTO_DIRECTO', $5) RETURNING id::text`,
			name, slug, mode, verified, auth).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	now := time.Now().UTC()
	old := now.AddDate(-1, -1, 0).Format(time.DateOnly)
	fresh := now.Format(time.DateOnly)
	auth := "Autorización ficticia de prueba"

	insert("Directorio Vencido Prueba", "vencido", "DIRECTORIO", old, nil)
	expiredBookable := insert("Autorizado Vencido Prueba", "autorizado-vencido", "SOLICITUD_HABILITADA", old, &auth)
	bookable := insert("Autorizado Vigente Prueba", "autorizado-vigente", "SOLICITUD_HABILITADA", fresh, &auth)

	got := accNames(listAccommodations(t, ""))
	for _, n := range got {
		if strings.Contains(n, "Vencido") {
			t.Fatalf("una verificación de más de 12 meses no debe listarse: %v", got)
		}
	}
	if !strings.Contains(strings.Join(got, ","), "Autorizado Vigente Prueba") {
		t.Fatalf("el real autorizado y vigente debe listarse: %v", got)
	}
	if status, _ := postBooking(t, bookingBody(expiredBookable)); status != http.StatusNotFound {
		t.Fatalf("real con verificación vencida admitió una solicitud: %d", status)
	}
	if status, out := postBooking(t, bookingBody(bookable)); status != http.StatusCreated {
		t.Fatalf("real autorizado y vigente: %d %v", status, out)
	}
	// Los demo no dependen de verified_at (D-EF-21).
	if status, _ := postBooking(t, bookingBody(activeAccID)); status != http.StatusCreated {
		t.Fatalf("el demo activo debe seguir admitiendo solicitudes: %d", status)
	}
}

// INT-D05 (EF4-AC01): 000004 y 000005 up → down → up en una base aislada que la prueba crea y
// elimina. Con datos del estado anterior, demo y directorio dentro.
func TestMigration000004_Reversible(t *testing.T) {
	ctx := context.Background()
	u, err := url.Parse(os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	name := strings.TrimSuffix(strings.TrimPrefix(u.Path, "/"), "_test") + "_mig_test"
	admin := *u
	admin.Path = "/postgres"
	conn, err := pgx.Connect(ctx, admin.String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	ident := pgx.Identifier{name}.Sanitize()
	if _, err := conn.Exec(ctx, "DROP DATABASE IF EXISTS "+ident+" WITH (FORCE)"); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, "CREATE DATABASE "+ident); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = conn.Exec(context.Background(), "DROP DATABASE IF EXISTS "+ident+" WITH (FORCE)") })

	mu := *u
	mu.Path = "/" + name
	db, err := pgxpool.New(ctx, mu.String())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	run := func(file string) error {
		sql, err := os.ReadFile(filepath.Join("../../../database/migrations", file))
		if err != nil {
			t.Fatal(err)
		}
		_, err = db.Exec(ctx, string(sql)) // protocolo simple: todo el archivo en una transacción implícita
		return err
	}
	must := func(file string) {
		t.Helper()
		if err := run(file); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
	}
	q := func(sql string) string {
		t.Helper()
		var s string
		if err := db.QueryRow(ctx, sql).Scan(&s); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		return s
	}

	for _, f := range []string{"000001_booking_flow.up.sql", "000002_attractions.up.sql", "000003_users.up.sql"} {
		must(f)
	}
	// Estado previo: los datos demo tal como los cargaba el seed antes de 000004, con una solicitud.
	if _, err := db.Exec(ctx, `INSERT INTO accommodations (id, name, accommodation_type, is_active) VALUES
		('8f7a2e41-1c99-4fd0-9b2c-87d9b10a6e13', 'Hotel Crepúsculo Demo', 'HOTEL', TRUE),
		('5e6f7a8b-9c0d-4e1f-8a2b-3c4d5e6f7a8b', 'Apartamento Cerro Demo (inactivo)', 'APARTAMENTO', FALSE);
		INSERT INTO booking_requests (accommodation_id, contact_name, contact_email, start_date, end_date, people_count)
		VALUES ('8f7a2e41-1c99-4fd0-9b2c-87d9b10a6e13', 'A', 'a@example.com', '2027-01-01', '2027-01-02', 1)`); err != nil {
		t.Fatal(err)
	}

	opCols := `SELECT count(*)::text FROM information_schema.columns
		WHERE table_name = 'accommodation_candidates' AND column_name IN ('operation_url', 'operation_date')`
	for round := 1; round <= 2; round++ {
		must("000004_accommodation_directory.up.sql")
		if got := q(`SELECT string_agg(is_demo::text || '/' || listing_mode, ',' ORDER BY name) FROM accommodations`); got != "true/SOLICITUD_HABILITADA,true/SOLICITUD_HABILITADA" {
			t.Fatalf("ronda %d: demo tras up = %s", round, got)
		}
		// 000005 (D-EF-25) también es reversible y solo afecta al registro de candidatos.
		must("000005_directory_operation_evidence.up.sql")
		must("000005_directory_operation_evidence.down.sql")
		if got := q(opCols); got != "0" {
			t.Fatalf("ronda %d: 000005 down dejó %s columnas", round, got)
		}
		must("000005_directory_operation_evidence.up.sql")
		if got := q(opCols); got != "2" {
			t.Fatalf("ronda %d: 000005 up creó %s columnas", round, got)
		}
		if _, err := db.Exec(ctx, `INSERT INTO accommodations (name, accommodation_type, slug, listing_mode, official_url, source_url, verified_at, verification_method)
			VALUES ('Real Prueba', 'ALQUILER_TEMPORAL', 'real-prueba', 'DIRECTORIO', 'https://x.example/', 'https://x.example/', CURRENT_DATE, 'SITIO_OFICIAL');
			INSERT INTO accommodation_candidates (dedupe_key, name, accommodation_type, locality, source_kind, import_batch)
			VALUES ('k', 'Candidato', 'HOTEL', 'Barquisimeto', 'SIN_FUENTE', 't')`); err != nil {
			t.Fatalf("ronda %d: datos de directorio: %v", round, err)
		}
		must("000005_directory_operation_evidence.down.sql")
		must("000004_accommodation_directory.down.sql")
		if got := q(`SELECT count(*)::text || '/' || (SELECT count(*) FROM booking_requests)::text FROM accommodations`); got != "2/1" {
			t.Fatalf("ronda %d: tras down quedan alojamientos/solicitudes = %s, se esperaba 2/1", round, got)
		}
		if got := q(`SELECT (to_regclass('public.accommodation_candidates') IS NULL)::text || '/' ||
			(SELECT count(*) FROM information_schema.columns WHERE table_name = 'accommodations' AND column_name IN ('slug','is_demo','listing_mode'))::text`); got != "true/0" {
			t.Fatalf("ronda %d: el esquema no volvió al estado anterior: %s", round, got)
		}
	}

	// Un real con solicitudes (autorizado) impide el down: falla entero y no borra nada.
	must("000004_accommodation_directory.up.sql")
	if _, err := db.Exec(ctx, `INSERT INTO accommodations (id, name, accommodation_type, slug, listing_mode, official_url, source_url, verified_at, verification_method, booking_authorization_ref)
		VALUES ('11111111-1111-4111-8111-111111111111', 'Autorizado', 'POSADA', 'autorizado', 'SOLICITUD_HABILITADA', 'https://x.example/', 'https://x.example/', CURRENT_DATE, 'CONTACTO_DIRECTO', 'ref');
		INSERT INTO booking_requests (accommodation_id, contact_name, contact_email, start_date, end_date, people_count)
		VALUES ('11111111-1111-4111-8111-111111111111', 'A', 'a@example.com', '2027-01-01', '2027-01-02', 1)`); err != nil {
		t.Fatal(err)
	}
	if err := run("000004_accommodation_directory.down.sql"); err == nil {
		t.Fatal("el down debía fallar con solicitudes sobre un alojamiento real")
	}
	if got := q(`SELECT (to_regclass('public.accommodation_candidates') IS NOT NULL)::text || '/' || count(*)::text FROM accommodations`); got != "true/3" {
		t.Fatalf("el down fallido dejó cambios a medias: %s", got)
	}
	fmt.Fprintln(os.Stderr, "INT-D05: 000004 y 000005 up/down/up verificados en", name)
}
