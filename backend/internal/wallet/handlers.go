package wallet

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/AntonioMuto/plof/backend/internal/auth"
	"github.com/AntonioMuto/plof/backend/internal/platform/httpx"
)

// Handlers espone portafoglio e bonus sotto /v1 (rotte autenticate).
type Handlers struct{ Service *Service }

// Routes registra le rotte (spec §12).
func (h *Handlers) Routes(r chi.Router) {
	r.Get("/me/wallet", httpx.H(h.balance))
	r.Get("/me/wallet/history", httpx.H(h.history))
	r.Post("/rewards/login", httpx.H(h.login))
}

func (h *Handlers) balance(w http.ResponseWriter, r *http.Request) error {
	b, err := h.Service.Balance(r.Context(), auth.UserID(r.Context()))
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, b)
	return nil
}

func (h *Handlers) history(w http.ResponseWriter, r *http.Request) error {
	var before int64
	if c := r.URL.Query().Get("cursor"); c != "" {
		var err error
		if before, err = strconv.ParseInt(c, 10, 64); err != nil || before <= 0 {
			return httpx.E(http.StatusBadRequest, "BAD_REQUEST", "invalid cursor")
		}
	}
	const limit = 50
	es, err := h.Service.History(r.Context(), auth.UserID(r.Context()), before, limit)
	if err != nil {
		return err
	}
	out := map[string]any{"entries": es}
	if len(es) == limit {
		out["next_cursor"] = strconv.FormatInt(es[len(es)-1].ID, 10)
	}
	httpx.JSON(w, http.StatusOK, out)
	return nil
}

func (h *Handlers) login(w http.ResponseWriter, r *http.Request) error {
	res, err := h.Service.ClaimDailyLogin(r.Context(), auth.UserID(r.Context()))
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, res)
	return nil
}
