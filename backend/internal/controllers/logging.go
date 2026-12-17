package controllers

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5/middleware"
)

// logEvent escribe un evento de trazabilidad operativa (D-EF-14, SPEC-EF-02 §3.1)
// con el request_id de la petición. Nunca recibe contraseñas, tokens, la cabecera
// Authorization ni datos de contacto.
func logEvent(l *slog.Logger, r *http.Request, event, result string, attrs ...any) {
	base := []any{"event", event, "result", result, "request_id", middleware.GetReqID(r.Context())}
	l.LogAttrs(r.Context(), slog.LevelInfo, event, argsToAttrs(append(base, attrs...))...)
}

func argsToAttrs(args []any) []slog.Attr {
	out := make([]slog.Attr, 0, len(args)/2)
	for i := 0; i+1 < len(args); i += 2 {
		k, _ := args[i].(string)
		out = append(out, slog.Any(k, args[i+1]))
	}
	return out
}

// requestLogger sustituye a middleware.Logger para que todo el log sea JSON.
// Registra método, ruta sin query, estado y duración; nunca cabeceras ni cuerpo.
func requestLogger(l *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			start := time.Now()
			next.ServeHTTP(ww, r)
			l.LogAttrs(r.Context(), slog.LevelInfo, "http.request",
				slog.String("event", "http.request"),
				slog.String("request_id", middleware.GetReqID(r.Context())),
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Int("status", ww.Status()),
				slog.Int64("duration_ms", time.Since(start).Milliseconds()),
			)
		})
	}
}
