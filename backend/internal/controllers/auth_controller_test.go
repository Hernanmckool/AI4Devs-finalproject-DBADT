package controllers_test

// Pruebas unitarias de SPEC-EF-02 §6: UNIT-L01 (login) y UNIT-M01–M04 (middleware).

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/controllers"
	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/services"
)

type authEnv struct {
	svc  *services.AuthService
	h    http.Handler
	logs *logBuffer
}

// newAuthEnv monta el login real y una ruta protegida que devuelve el id del ADMIN.
func newAuthEnv(t *testing.T) *authEnv {
	t.Helper()
	svc, err := services.NewAuthService(newUserRepo(), testSecret)
	if err != nil {
		t.Fatal(err)
	}
	svc.WithClock(func() time.Time { return fixedNow })
	logs := &logBuffer{}
	log := slog.New(slog.NewJSONHandler(logs, nil))
	auth := controllers.NewAuthController(svc, log)
	r := chi.NewRouter()
	r.Post("/api/v1/auth/login", auth.Login)
	r.With(auth.RequireAdmin).Get("/protegida", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(controllers.AdminID(r.Context())))
	})
	return &authEnv{svc: svc, h: r, logs: logs}
}

func (e *authEnv) login(t *testing.T, body string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(body))
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("respuesta no JSON (%d): %s", rec.Code, rec.Body.String())
	}
	return rec.Code, out
}

func (e *authEnv) protected(t *testing.T, authorization string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/protegida", nil)
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	return rec
}

func sign(t *testing.T, method jwt.SigningMethod, key any, claims jwt.MapClaims) string {
	t.Helper()
	tok, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func validClaims(sub string) jwt.MapClaims {
	return jwt.MapClaims{
		"sub": sub, "role": "ADMIN", "iss": services.TokenIssuer,
		"iat": fixedNow.Unix(), "exp": fixedNow.Add(time.Hour).Unix(),
	}
}

// EF2-AC01
func TestLogin_ValidAdmin_Returns200WithHS256Token(t *testing.T) {
	e := newAuthEnv(t)
	code, out := e.login(t, `{"email":"  ADMIN@Example.com ","password":"`+adminPass+`"}`)
	if code != http.StatusOK {
		t.Fatalf("estado %d: %v", code, out)
	}
	if out["token_type"] != "Bearer" {
		t.Errorf("token_type = %v", out["token_type"])
	}
	if out["expires_at"] != fixedNow.Add(8*time.Hour).Format(time.RFC3339) {
		t.Errorf("expires_at = %v, se esperaba +8 h", out["expires_at"])
	}
	tok := out["access_token"].(string)
	parsed, err := jwt.Parse(tok, func(*jwt.Token) (any, error) { return testSecret, nil },
		jwt.WithTimeFunc(func() time.Time { return fixedNow }))
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Method.Alg() != "HS256" {
		t.Errorf("alg = %s", parsed.Method.Alg())
	}
	c := parsed.Claims.(jwt.MapClaims)
	if c["sub"] != adminID || c["role"] != "ADMIN" || c["iss"] != services.TokenIssuer {
		t.Errorf("claims = %v", c)
	}
	if rec := e.protected(t, "Bearer "+tok); rec.Code != http.StatusOK || rec.Body.String() != adminID {
		t.Errorf("el token emitido no da acceso: %d %s", rec.Code, rec.Body.String())
	}
	assertNotLogged(t, e.logs.String(), adminPass, tok)
	if !strings.Contains(e.logs.String(), `"event":"auth.login","result":"success"`) {
		t.Errorf("falta auth.login success en el log:\n%s", e.logs.String())
	}
}

// EF2-AC02: mismo 401 en todos los casos, sin revelar si el correo existe.
func TestLogin_InvalidCredentials_SameGeneric401(t *testing.T) {
	cases := map[string]string{
		"contraseña incorrecta": `{"email":"admin@example.com","password":"otra-contraseña-larga"}`,
		"correo inexistente":    `{"email":"nadie@example.com","password":"` + adminPass + `"}`,
		"usuario inactivo":      `{"email":"inactivo@example.com","password":"` + adminPass + `"}`,
		"rol TOURIST":           `{"email":"turista@example.com","password":"` + adminPass + `"}`,
		"contraseña > 72 bytes": `{"email":"admin@example.com","password":"` + adminPass + strings.Repeat("x", 80) + `"}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			e := newAuthEnv(t)
			code, out := e.login(t, body)
			if code != http.StatusUnauthorized || out["error"] != "INVALID_CREDENTIALS" || out["message"] != "Correo o contraseña incorrectos." {
				t.Fatalf("got %d %v", code, out)
			}
			if _, ok := out["details"]; ok {
				t.Errorf("no debe dar detalles: %v", out)
			}
			logs := e.logs.String()
			assertNotLogged(t, logs, adminPass, "nadie@example.com", "inactivo@example.com", "turista@example.com", "admin@example.com")
			if !strings.Contains(logs, `"result":"invalid_credentials"`) || strings.Contains(logs, "user_id") {
				t.Errorf("log inesperado:\n%s", logs)
			}
		})
	}
}

// UNIT-L01 / EF2-AC03
func TestLogin_InvalidBody_Returns400(t *testing.T) {
	cases := map[string]struct{ body, field string }{
		"sin campos":       {`{}`, "email"},
		"sin contraseña":   {`{"email":"admin@example.com"}`, "password"},
		"contraseña vacía": {`{"email":"admin@example.com","password":""}`, "password"},
		"correo en blanco": {`{"email":"   ","password":"x"}`, "email"},
		"correo con NUL":   {`{"email":"a\u0000@example.com","password":"x"}`, "email"},
		"JSON mal formado": {`{"email":`, "body"},
		"tipo incorrecto":  {`{"email":1,"password":"x"}`, "email"},
		"varios objetos":   {`{"email":"a","password":"b"}{}`, "body"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			e := newAuthEnv(t)
			code, out := e.login(t, tc.body)
			if code != http.StatusBadRequest || out["error"] != "VALIDATION_ERROR" {
				t.Fatalf("got %d %v", code, out)
			}
			if d, _ := out["details"].(map[string]any); d[tc.field] == nil {
				t.Errorf("details sin %q: %v", tc.field, out["details"])
			}
		})
	}
}

func assert401(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	if rec.Code != http.StatusUnauthorized || out["error"] != "AUTHENTICATION_REQUIRED" {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
	if !strings.HasPrefix(rec.Header().Get("WWW-Authenticate"), "Bearer") {
		t.Errorf("falta WWW-Authenticate: Bearer")
	}
}

// UNIT-M01
func TestRequireAdmin_MissingOrMalformedHeader_401(t *testing.T) {
	for name, h := range map[string]string{
		"sin cabecera": "", "esquema Basic": "Basic YWRtaW46eA==", "Bearer vacío": "Bearer ", "basura": "Bearer no-es-un-jwt",
	} {
		t.Run(name, func(t *testing.T) {
			e := newAuthEnv(t)
			assert401(t, e.protected(t, h))
		})
	}
}

// UNIT-M02: firma inválida, otro algoritmo (incluido none), otro emisor, sub no UUID.
func TestRequireAdmin_BadSignatureOrAlgorithm_401(t *testing.T) {
	noIss := validClaims(adminID)
	delete(noIss, "iss")
	otherIss := validClaims(adminID)
	otherIss["iss"] = "otro-emisor"
	noExp := validClaims(adminID)
	delete(noExp, "exp")
	cases := map[string]string{
		"otro secreto": sign(t, jwt.SigningMethodHS256, []byte("otro-secreto-distinto-de-32-bytes-o-mas!"), validClaims(adminID)),
		"HS512":        sign(t, jwt.SigningMethodHS512, testSecret, validClaims(adminID)),
		"alg none":     sign(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, validClaims(adminID)),
		"sin iss":      sign(t, jwt.SigningMethodHS256, testSecret, noIss),
		"otro iss":     sign(t, jwt.SigningMethodHS256, testSecret, otherIss),
		"sin exp":      sign(t, jwt.SigningMethodHS256, testSecret, noExp),
		"sub no UUID":  sign(t, jwt.SigningMethodHS256, testSecret, validClaims("admin")),
	}
	for name, tok := range cases {
		t.Run(name, func(t *testing.T) {
			e := newAuthEnv(t)
			assert401(t, e.protected(t, "Bearer "+tok))
			if !strings.Contains(e.logs.String(), `"reason":"invalid_token"`) {
				t.Errorf("reason esperado invalid_token:\n%s", e.logs.String())
			}
			assertNotLogged(t, e.logs.String(), tok)
		})
	}
}

// UNIT-M03
func TestRequireAdmin_ExpiredToken_401(t *testing.T) {
	e := newAuthEnv(t)
	_, out := e.login(t, `{"email":"admin@example.com","password":"`+adminPass+`"}`)
	tok := out["access_token"].(string)
	e.svc.WithClock(func() time.Time { return fixedNow.Add(8*time.Hour + time.Second) })
	assert401(t, e.protected(t, "Bearer "+tok))
	if !strings.Contains(e.logs.String(), `"reason":"expired_token"`) {
		t.Errorf("reason esperado expired_token:\n%s", e.logs.String())
	}
}

// UNIT-M04 y D-EF-13: el rol y el estado se leen de la base en cada petición.
func TestRequireAdmin_RoleAndActiveStatusFromDatabase(t *testing.T) {
	e := newAuthEnv(t)
	rec := e.protected(t, "Bearer "+sign(t, jwt.SigningMethodHS256, testSecret, validClaims(touristID)))
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	if rec.Code != http.StatusForbidden || out["error"] != "FORBIDDEN" {
		t.Fatalf("TOURIST: got %d %s", rec.Code, rec.Body.String())
	}
	assert401(t, e.protected(t, "Bearer "+sign(t, jwt.SigningMethodHS256, testSecret, validClaims(inactiveID))))
	assert401(t, e.protected(t, "Bearer "+sign(t, jwt.SigningMethodHS256, testSecret, validClaims("11111111-2222-4333-8444-555555555555"))))
	logs := e.logs.String()
	for _, want := range []string{`"result":"forbidden"`, `"reason":"not_admin"`, `"reason":"inactive_user"`, `"user_id":"` + touristID + `"`} {
		if !strings.Contains(logs, want) {
			t.Errorf("falta %s en el log:\n%s", want, logs)
		}
	}
	if rec := e.protected(t, "bearer "+sign(t, jwt.SigningMethodHS256, testSecret, validClaims(adminID))); rec.Code != http.StatusOK {
		t.Errorf("el esquema no distingue mayúsculas (RFC 7235): %d", rec.Code)
	}
}

func TestNewAuthService_RejectsShortSecret(t *testing.T) {
	if _, err := services.NewAuthService(newUserRepo(), []byte("corto")); err == nil {
		t.Fatal("se esperaba error con un secreto de menos de 32 bytes (D-EF-15)")
	}
}
