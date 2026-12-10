package match

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/AntonioMuto/plof/backend/internal/auth"
	"github.com/AntonioMuto/plof/backend/internal/game"
	"github.com/AntonioMuto/plof/backend/internal/platform/httpx"
	"github.com/AntonioMuto/plof/backend/internal/play"
)

// Handlers espone i match sotto /v1 (rotte autenticate).
type Handlers struct{ Service *Service }

// Routes registra le rotte (spec §12).
func (h *Handlers) Routes(r chi.Router) {
	r.Post("/matches", httpx.H(h.create))
	r.Get("/matches", httpx.H(h.list))
	r.Get("/matches/{id}", httpx.H(h.get))
	r.Post("/matches/{id}/accept", httpx.H(h.accept))
	r.Post("/matches/{id}/decline", httpx.H(h.decline))
	r.Post("/matches/{id}/cancel", httpx.H(h.cancel))
	r.Post("/matches/{id}/rounds/{n}/start", httpx.H(h.start))
	r.Get("/matches/{id}/recap", httpx.H(h.recap))
	r.Get("/bots", httpx.H(h.bots))
}

func (h *Handlers) bots(w http.ResponseWriter, r *http.Request) error {
	lang := game.Lang(r.URL.Query().Get("lang"))
	if lang == "" {
		lang = game.Italian
	}
	bs, err := h.Service.Bots(r.Context(), auth.UserID(r.Context()), lang)
	if err != nil {
		return apiErr(err)
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"bots": bs})
	return nil
}

func (h *Handlers) create(w http.ResponseWriter, r *http.Request) error {
	var req CreateRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	v, err := h.Service.Create(r.Context(), auth.UserID(r.Context()), req)
	if err != nil {
		return apiErr(err)
	}
	httpx.JSON(w, http.StatusCreated, v)
	return nil
}

func (h *Handlers) list(w http.ResponseWriter, r *http.Request) error {
	f := ListFilter(r.URL.Query().Get("status"))
	switch f {
	case "":
		f = ListActive
	case ListActive, ListFinished:
	default:
		return httpx.E(http.StatusBadRequest, "BAD_REQUEST", "status must be active or finished")
	}
	vs, err := h.Service.List(r.Context(), auth.UserID(r.Context()), f)
	if err != nil {
		return apiErr(err)
	}
	if vs == nil {
		vs = []*View{}
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"matches": vs})
	return nil
}

func (h *Handlers) get(w http.ResponseWriter, r *http.Request) error {
	v, err := h.Service.View(r.Context(), auth.UserID(r.Context()), chi.URLParam(r, "id"))
	if err != nil {
		return apiErr(err)
	}
	httpx.JSON(w, http.StatusOK, v)
	return nil
}

func (h *Handlers) accept(w http.ResponseWriter, r *http.Request) error {
	v, err := h.Service.Accept(r.Context(), auth.UserID(r.Context()), chi.URLParam(r, "id"))
	if err != nil {
		return apiErr(err)
	}
	httpx.JSON(w, http.StatusOK, v)
	return nil
}

func (h *Handlers) decline(w http.ResponseWriter, r *http.Request) error {
	if err := h.Service.Decline(r.Context(), auth.UserID(r.Context()), chi.URLParam(r, "id")); err != nil {
		return apiErr(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *Handlers) cancel(w http.ResponseWriter, r *http.Request) error {
	if err := h.Service.Cancel(r.Context(), auth.UserID(r.Context()), chi.URLParam(r, "id")); err != nil {
		return apiErr(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *Handlers) start(w http.ResponseWriter, r *http.Request) error {
	n, err := strconv.Atoi(chi.URLParam(r, "n"))
	if err != nil {
		return apiErr(ErrRoundInvalid)
	}
	v, err := h.Service.StartRound(r.Context(), auth.UserID(r.Context()), chi.URLParam(r, "id"), n)
	if err != nil {
		return apiErr(err)
	}
	httpx.JSON(w, http.StatusOK, v)
	return nil
}

func (h *Handlers) recap(w http.ResponseWriter, r *http.Request) error {
	n, err := strconv.Atoi(r.URL.Query().Get("round"))
	if err != nil {
		return apiErr(ErrRoundInvalid)
	}
	rc, err := h.Service.Recap(r.Context(), auth.UserID(r.Context()), chi.URLParam(r, "id"), n)
	if err != nil {
		return apiErr(err)
	}
	httpx.JSON(w, http.StatusOK, rc)
	return nil
}

func apiErr(err error) error {
	for _, m := range []struct {
		err    error
		status int
		code   string
	}{
		{ErrNotFound, http.StatusNotFound, "MATCH_NOT_FOUND"},
		{ErrLangUnavailable, http.StatusServiceUnavailable, "LANG_UNAVAILABLE"},
		{play.ErrLangUnavailable, http.StatusServiceUnavailable, "LANG_UNAVAILABLE"},
		{ErrModeUnavailable, http.StatusBadRequest, "MODE_UNAVAILABLE"},
		{ErrOpponentNotFound, http.StatusNotFound, "OPPONENT_NOT_FOUND"},
		{ErrOpponentInvalid, http.StatusBadRequest, "OPPONENT_INVALID"},
		{ErrTooManyMatches, http.StatusConflict, "TOO_MANY_MATCHES"},
		{ErrNotYourTurn, http.StatusConflict, "NOT_YOUR_TURN"},
		{ErrRoundPlayed, http.StatusConflict, "ROUND_ALREADY_PLAYED"},
		{ErrRoundInvalid, http.StatusBadRequest, "ROUND_INVALID"},
		{ErrClosed, http.StatusConflict, "MATCH_CLOSED"},
		{ErrNotInvited, http.StatusConflict, "NOT_INVITED"},
		{ErrNotCancellable, http.StatusConflict, "NOT_CANCELLABLE"},
		{ErrRecapUnavailable, http.StatusConflict, "RECAP_UNAVAILABLE"},
		{ErrStakeInvalid, http.StatusBadRequest, "STAKE_INVALID"},
		{ErrNotEligible, http.StatusForbidden, "RUBIES_NOT_ELIGIBLE"},
		{ErrInsufficient, http.StatusConflict, "RUBIES_INSUFFICIENT"},
		{ErrBotNotFound, http.StatusNotFound, "BOT_NOT_FOUND"},
		{ErrBotLocked, http.StatusForbidden, "BOT_LOCKED"},
	} {
		if errors.Is(err, m.err) {
			return httpx.E(m.status, m.code, "%v", err)
		}
	}
	return err
}
