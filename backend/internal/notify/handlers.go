package notify

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/AntonioMuto/plof/backend/internal/auth"
	"github.com/AntonioMuto/plof/backend/internal/platform/httpx"
)

// Handlers espone dispositivi e preferenze sotto /v1 (rotte autenticate).
type Handlers struct{ Service *Service }

// Routes registra le rotte.
func (h *Handlers) Routes(r chi.Router) {
	r.Post("/me/devices", httpx.H(h.register))
	r.Delete("/me/devices/{token}", httpx.H(h.unregister))
	r.Get("/me/notifications", httpx.H(h.prefs))
	r.Patch("/me/notifications", httpx.H(h.updatePrefs))
}

func (h *Handlers) register(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Token    string `json:"token"`
		Platform string `json:"platform"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	if len(req.Token) < 20 || len(req.Token) > 4096 {
		return httpx.E(http.StatusBadRequest, "TOKEN_INVALID", "invalid device token")
	}
	if req.Platform != "" && req.Platform != "android" && req.Platform != "ios" {
		return httpx.E(http.StatusBadRequest, "PLATFORM_INVALID", "platform must be android or ios")
	}
	if err := h.Service.Register(r.Context(), auth.UserID(r.Context()), req.Token, req.Platform); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *Handlers) unregister(w http.ResponseWriter, r *http.Request) error {
	if err := h.Service.Unregister(r.Context(), auth.UserID(r.Context()), chi.URLParam(r, "token")); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *Handlers) prefs(w http.ResponseWriter, r *http.Request) error {
	p, err := h.Service.GetPrefs(r.Context(), auth.UserID(r.Context()))
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, p)
	return nil
}

func (h *Handlers) updatePrefs(w http.ResponseWriter, r *http.Request) error {
	var p PrefsPatch
	if err := httpx.Decode(r, &p); err != nil {
		return err
	}
	out, err := h.Service.UpdatePrefs(r.Context(), auth.UserID(r.Context()), p)
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, out)
	return nil
}
