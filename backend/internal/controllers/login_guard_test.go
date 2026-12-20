package controllers

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestLoginGuard_DisabledWithoutToken(t *testing.T) {
	if NewLoginGuard("", 3, time.Minute) != nil {
		t.Fatal("sin token el guardián debe ser nil")
	}
	var g *LoginGuard
	called := false
	h := g.Wrap(func(w http.ResponseWriter, r *http.Request) { called = true })
	h(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil))
	if !called {
		t.Fatal("guardián nil no debe bloquear")
	}
}

func TestLoginGuard_TokenAndRateLimit(t *testing.T) {
	now := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	g := NewLoginGuard("secreto-compartido", 3, 10*time.Minute).WithClock(func() time.Time { return now })
	status := http.StatusUnauthorized
	h := g.Wrap(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(status) })
	do := func(token, ip string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
		if token != "" {
			req.Header.Set(LoginProxyTokenHeader, token)
		}
		req.Header.Set(LoginClientIPHeader, ip)
		rec := httptest.NewRecorder()
		h(rec, req)
		return rec
	}
	if c := do("", "1.1.1.1").Code; c != http.StatusForbidden {
		t.Fatalf("sin token = %d, se esperaba 403", c)
	}
	if c := do("otro", "1.1.1.1").Code; c != http.StatusForbidden {
		t.Fatalf("token incorrecto = %d, se esperaba 403", c)
	}
	for i := 0; i < 3; i++ {
		if c := do("secreto-compartido", "1.1.1.1").Code; c != http.StatusUnauthorized {
			t.Fatalf("intento %d = %d, se esperaba 401", i+1, c)
		}
	}
	rec := do("secreto-compartido", "1.1.1.1")
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("cuarto intento = %d (Retry-After %q), se esperaba 429", rec.Code, rec.Header().Get("Retry-After"))
	}
	status = http.StatusOK
	if c := do("secreto-compartido", "2.2.2.2").Code; c != http.StatusOK {
		t.Fatalf("otra IP = %d, no debe quedar bloqueada", c)
	}
	now = now.Add(10 * time.Minute)
	if c := do("secreto-compartido", "1.1.1.1").Code; c != http.StatusOK {
		t.Fatalf("tras la ventana = %d, se esperaba 200", c)
	}
}
