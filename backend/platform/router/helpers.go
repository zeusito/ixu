package router

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"backend/platform/terrors"
)

const jsonContentType = "application/json; charset=utf-8"

// WriteJSON writes value as JSON with the given HTTP status code.
func WriteJSON(w http.ResponseWriter, status int, value any) {
	data, err := json.Marshal(value)
	if err != nil {
		slog.Error("router: failed to encode JSON response", "error", err)
		w.Header().Set("Content-Type", jsonContentType)
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":{"code":"INTERNAL_ERROR","message":"internal server error"}}` + "\n"))
		return
	}

	data = append(data, '\n')
	w.Header().Set("Content-Type", jsonContentType)
	w.WriteHeader(status)
	if _, err := w.Write(data); err != nil {
		slog.Debug("router: failed to write JSON response", "error", err)
	}
}

// WriteError writes a standardized error response derived from err.
//
// Terrors are mapped to their HTTP status, code, message, and validation
// fields. Non-terrors errors are logged and returned as a generic 500
// INTERNAL_ERROR without exposing internal details.
func WriteError(w http.ResponseWriter, err error) {
	terror, ok := terrors.AsTerror(err)
	if !ok {
		slog.Error("router: unhandled error", slog.Any("error", err))
		terror = terrors.Terror{}
	}

	WriteJSON(w, terror.HTTPStatus(), ErrorResponse{
		Error: ErrorBody{
			Code:    terror.HTTPCode(),
			Message: terror.HTTPMessage(),
			Fields:  terror.Fields(),
		},
	})
}
