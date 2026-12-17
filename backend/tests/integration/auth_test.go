// Pruebas de integración de SPEC-EF-02 (F5): tabla users, login y middleware
// RequireAdmin contra PostgreSQL real.
package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/controllers"
	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/repositories"
	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/services"
)

// logBuffer captura el log JSON de forma segura entre goroutines.
type logBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *logBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

// since devuelve lo escrito desde la marca indicada.
func (b *logBuffer) since(mark int) string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()[mark:]
}

func (b *logBuffer) mark() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Len()
}

const testAdminPassword = "clave-de-integracion-larga"

// createAdmin da de alta un ADMIN con el mismo servicio que usa `make admin-create`.
func createAdmin(t *testing.T, email string) string {
	t.Helper()
	u, err := services.NewAccountService(repositories.NewUserRepository(pool)).
		CreateAdmin(context.Background(), "Admin de prueba", email, testAdminPassword)
	if err != nil {
		t.Fatal(err)
	}
	return u.ID
}

func login(t *testing.T, email, password string) (int, map[string]any) {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	resp, err := http.Post(api.URL+"/api/v1/auth/login", "application/json", bytes.NewReader(body))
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

func adminToken(t *testing.T, email string) string {
	t.Helper()
	code, out := login(t, email, testAdminPassword)
	if code != http.StatusOK {
		t.Fatalf("login %s: %d %v", email, code, out)
	}
	return out["access_token"].(string)
}

func execSQL(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

// INT-U01: restricciones de users.
func TestUsersTable_Constraints(t *testing.T) {
	createAdmin(t, "u01@example.com")
	for name, sql := range map[string]string{
		"correo duplicado":      `INSERT INTO users (email, role) VALUES ('u01@example.com', 'ADMIN')`,
		"correo con mayúsculas": `INSERT INTO users (email, role) VALUES ('U01b@example.com', 'ADMIN')`,
		"rol inválido":          `INSERT INTO users (email, role) VALUES ('u01c@example.com', 'ROOT')`,
	} {
		if _, err := pool.Exec(context.Background(), sql); err == nil {
			t.Errorf("%s: la base aceptó la fila", name)
		}
	}
	var role string
	exec(t, `INSERT INTO users (email) VALUES ('u01d@example.com')`)
	if err := pool.QueryRow(context.Background(), `SELECT role FROM users WHERE email = 'u01d@example.com'`).Scan(&role); err != nil || role != "TOURIST" {
		t.Errorf("rol por defecto = %q, %v (DC-02: TOURIST)", role, err)
	}
	if _, err := services.NewAccountService(repositories.NewUserRepository(pool)).
		CreateAdmin(context.Background(), "Otro", "U01@Example.com", testAdminPassword); err == nil {
		t.Error("create-admin aceptó un correo existente")
	}
}

// INT-L01
func TestLogin_ValidAdmin(t *testing.T) {
	createAdmin(t, "l01@example.com")
	code, out := login(t, " L01@Example.com ", testAdminPassword)
	if code != http.StatusOK || out["token_type"] != "Bearer" || out["access_token"] == "" || out["expires_at"] == nil {
		t.Fatalf("got %d %v", code, out)
	}
}

// INT-L02: mismo 401 para contraseña incorrecta, correo inexistente e inactivo.
func TestLogin_InvalidCredentials_SameResponse(t *testing.T) {
	createAdmin(t, "l02@example.com")
	createAdmin(t, "l02-inactivo@example.com")
	exec(t, `UPDATE users SET is_active = false WHERE email = 'l02-inactivo@example.com'`)

	var bodies []string
	for _, c := range [][2]string{
		{"l02@example.com", "contraseña-equivocada"},
		{"nadie-l02@example.com", testAdminPassword},
		{"l02-inactivo@example.com", testAdminPassword},
	} {
		code, out := login(t, c[0], c[1])
		if code != http.StatusUnauthorized {
			t.Fatalf("%s: %d %v", c[0], code, out)
		}
		b, _ := json.Marshal(out)
		bodies = append(bodies, string(b))
	}
	if bodies[0] != bodies[1] || bodies[1] != bodies[2] {
		t.Errorf("las respuestas difieren y revelan información:\n%s", strings.Join(bodies, "\n"))
	}
}

// protectedServer monta RequireAdmin real (servicio + PostgreSQL) sobre una ruta
// de prueba; en F6 las rutas administrativas reales lo usan igual.
func protectedServer(t *testing.T) *httptest.Server {
	t.Helper()
	svc, err := services.NewAuthService(repositories.NewUserRepository(pool), authSecret)
	if err != nil {
		t.Fatal(err)
	}
	auth := controllers.NewAuthController(svc, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	srv := httptest.NewServer(auth.RequireAdmin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(controllers.AdminID(r.Context())))
	})))
	t.Cleanup(srv.Close)
	return srv
}

func getWithToken(t *testing.T, url, token string) int {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, url, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return resp.StatusCode
}

// INT-M01 (D-EF-13) e INT-M02.
func TestRequireAdmin_RevocationAndRole(t *testing.T) {
	srv := protectedServer(t)
	createAdmin(t, "m01@example.com")
	tok := adminToken(t, "m01@example.com")
	if got := getWithToken(t, srv.URL, tok); got != http.StatusOK {
		t.Fatalf("token válido: %d", got)
	}
	if got := getWithToken(t, srv.URL, ""); got != http.StatusUnauthorized {
		t.Errorf("sin token: %d", got)
	}

	exec(t, `UPDATE users SET role = 'TOURIST' WHERE email = 'm01@example.com'`)
	if got := getWithToken(t, srv.URL, tok); got != http.StatusForbidden {
		t.Errorf("INT-M02 TOURIST con token emitido como ADMIN: %d, se esperaba 403", got)
	}

	exec(t, `UPDATE users SET role = 'ADMIN', is_active = false WHERE email = 'm01@example.com'`)
	if got := getWithToken(t, srv.URL, tok); got != http.StatusUnauthorized {
		t.Errorf("INT-M01 usuario desactivado tras emitir el token: %d, se esperaba 401", got)
	}
}

// INT-LOG01 (parte de F5): eventos de login sin contraseña, token ni correo del intento fallido.
func TestAuthLogging_NoSecrets(t *testing.T) {
	createAdmin(t, "log01@example.com")
	mark := apiLogs.mark()
	tok := adminToken(t, "log01@example.com")
	login(t, "log01-falla@example.com", "contraseña-secreta-fallida")
	logs := apiLogs.since(mark)

	for _, want := range []string{`"event":"auth.login","result":"success"`, `"event":"auth.login","result":"invalid_credentials"`, `"request_id":"`} {
		if !strings.Contains(logs, want) {
			t.Errorf("falta %s en el log:\n%s", want, logs)
		}
	}
	for _, banned := range []string{testAdminPassword, "contraseña-secreta-fallida", tok, "log01-falla@example.com", "log01@example.com"} {
		if strings.Contains(logs, banned) {
			t.Errorf("el log contiene %q", banned)
		}
	}
}
