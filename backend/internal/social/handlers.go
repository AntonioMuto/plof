package social

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/AntonioMuto/plof/backend/internal/auth"
	"github.com/AntonioMuto/plof/backend/internal/platform/httpx"
)

// Handlers espone amici, blocchi e segnalazioni sotto /v1 (rotte autenticate).
type Handlers struct{ Service *Service }

// Routes registra le rotte (spec §12, Social).
func (h *Handlers) Routes(r chi.Router) {
	r.Get("/friends", httpx.H(h.list))
	r.Post("/friends", httpx.H(h.add))
	r.Delete("/friends/{id}", httpx.H(h.remove))
	r.Get("/blocks", httpx.H(h.blocked))
	r.Post("/blocks", httpx.H(h.block))
	r.Delete("/blocks/{id}", httpx.H(h.unblock))
	r.Post("/reports", httpx.H(h.report))
}

func (h *Handlers) list(w http.ResponseWriter, r *http.Request) error {
	f, err := h.Service.List(r.Context(), auth.UserID(r.Context()))
	if err != nil {
		return apiErr(err)
	}
	httpx.JSON(w, http.StatusOK, f)
	return nil
}

func (h *Handlers) add(w http.ResponseWriter, r *http.Request) error {
	var t Target
	if err := httpx.Decode(r, &t); err != nil {
		return err
	}
	status, u, err := h.Service.Add(r.Context(), auth.UserID(r.Context()), t)
	if err != nil {
		return apiErr(err)
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"status": status, "user": u})
	return nil
}

func (h *Handlers) remove(w http.ResponseWriter, r *http.Request) error {
	if err := h.Service.Remove(r.Context(), auth.UserID(r.Context()), chi.URLParam(r, "id")); err != nil {
		return apiErr(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *Handlers) blocked(w http.ResponseWriter, r *http.Request) error {
	us, err := h.Service.Blocked(r.Context(), auth.UserID(r.Context()))
	if err != nil {
		return apiErr(err)
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"blocked": us})
	return nil
}

func (h *Handlers) block(w http.ResponseWriter, r *http.Request) error {
	var t Target
	if err := httpx.Decode(r, &t); err != nil {
		return err
	}
	if err := h.Service.Block(r.Context(), auth.UserID(r.Context()), t); err != nil {
		return apiErr(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *Handlers) unblock(w http.ResponseWriter, r *http.Request) error {
	if err := h.Service.Unblock(r.Context(), auth.UserID(r.Context()), chi.URLParam(r, "id")); err != nil {
		return apiErr(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *Handlers) report(w http.ResponseWriter, r *http.Request) error {
	var req ReportRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	if err := h.Service.Report(r.Context(), auth.UserID(r.Context()), req); err != nil {
		return apiErr(err)
	}
	w.WriteHeader(http.StatusAccepted)
	return nil
}

func apiErr(err error) error {
	for _, m := range []struct {
		err    error
		status int
		code   string
	}{
		{ErrUserNotFound, http.StatusNotFound, "USER_NOT_FOUND"},
		{ErrSelf, http.StatusBadRequest, "SELF_NOT_ALLOWED"},
		{ErrTooManyFriends, http.StatusConflict, "TOO_MANY_FRIENDS"},
		{ErrTooManyRequests, http.StatusConflict, "TOO_MANY_REQUESTS"},
		{ErrReasonInvalid, http.StatusBadRequest, "REASON_INVALID"},
		{ErrTooManyReports, http.StatusTooManyRequests, "TOO_MANY_REPORTS"},
		{ErrMatchInvalid, http.StatusBadRequest, "MATCH_INVALID"},
	} {
		if errors.Is(err, m.err) {
			return httpx.E(m.status, m.code, "%v", err)
		}
	}
	return err
}
