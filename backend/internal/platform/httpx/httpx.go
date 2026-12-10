// Package httpx contiene gli aiuti comuni per le API JSON: risposte, errori con codice stabile,
// lettura del corpo delle richieste.
package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
)

// Error è un errore destinato al client: codice stabile (il client lo traduce) e messaggio
// tecnico in inglese per i log e il debug (spec §12).
type Error struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

// E crea un errore per il client.
func E(status int, code, format string, args ...any) *Error {
	return &Error{Status: status, Code: code, Message: fmt.Sprintf(format, args...)}
}

// Errori comuni.
var (
	ErrUnauthorized = E(http.StatusUnauthorized, "UNAUTHORIZED", "missing or invalid access token")
	ErrNotFound     = E(http.StatusNotFound, "NOT_FOUND", "not found")
	ErrBadJSON      = E(http.StatusBadRequest, "BAD_REQUEST", "invalid JSON body")
)

// HandlerFunc è un handler che può restituire un errore.
type HandlerFunc func(w http.ResponseWriter, r *http.Request) error

// H adatta un HandlerFunc a http.HandlerFunc: gli *Error diventano risposte con il loro codice,
// gli altri errori diventano 500 e finiscono nel log senza dettagli al client.
func H(f HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := f(w, r)
		if err == nil {
			return
		}
		var e *Error
		if errors.As(err, &e) {
			JSON(w, e.Status, e)
			return
		}
		slog.ErrorContext(r.Context(), "errore interno", "method", r.Method, "path", r.URL.Path, "err", err)
		JSON(w, http.StatusInternalServerError, &Error{Code: "INTERNAL", Message: "internal error"})
	}
}

// JSON scrive v come JSON con lo stato indicato.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

// Decode legge il corpo JSON in v (al massimo 64 KiB, campi sconosciuti rifiutati).
func Decode(r *http.Request, v any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 64<<10))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return E(http.StatusBadRequest, "BAD_REQUEST", "invalid JSON body: %v", err)
	}
	return nil
}
