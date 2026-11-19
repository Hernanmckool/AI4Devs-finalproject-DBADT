// Package controllers traduce HTTP ⇄ Service: decodifica JSON, invoca el Service
// y convierte los errores de dominio en respuestas del contrato OpenAPI.
package controllers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/dto"
	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/models"
)

const maxBodyBytes = 64 << 10

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeError convierte errores de dominio en el schema Error. Los errores no
// previstos se registran en el log (sin cuerpo de la petición) y se responden
// como 500 sin detalles internos (TICKET-002 §5.14).
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	var ve *models.ValidationError
	switch {
	case errors.As(err, &ve):
		writeJSON(w, http.StatusBadRequest, dto.Error{Error: "VALIDATION_ERROR", Message: ve.Message, Details: ve.Fields})
	case errors.Is(err, models.ErrServiceNotAvailable):
		writeJSON(w, http.StatusNotFound, dto.Error{Error: "SERVICE_NOT_AVAILABLE", Message: "El servicio solicitado no admite solicitudes nuevas."})
	default:
		slog.Error("internal error", "method", r.Method, "path", r.URL.Path, "err", err)
		writeJSON(w, http.StatusInternalServerError, dto.Error{Error: "INTERNAL_ERROR", Message: "Ocurrió un error inesperado. Inténtalo más tarde."})
	}
}

// decodeJSON aplica la validación estructural: JSON bien formado, un único
// objeto y tipos compatibles. Los campos desconocidos se ignoran (D-E2-09).
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	if err := dec.Decode(dst); err != nil {
		details := map[string]string{"body": "Debe ser un objeto JSON válido."}
		var te *json.UnmarshalTypeError
		if errors.As(err, &te) && te.Field != "" {
			details = map[string]string{te.Field: "Tipo de dato inválido."}
		}
		return &models.ValidationError{Message: "El cuerpo de la solicitud no es válido.", Fields: details}
	}
	if dec.More() {
		return &models.ValidationError{Message: "El cuerpo de la solicitud no es válido.", Fields: map[string]string{"body": "Debe contener un único objeto JSON."}}
	}
	return nil
}
