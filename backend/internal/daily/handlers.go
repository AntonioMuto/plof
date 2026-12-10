package daily

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/AntonioMuto/plof/backend/internal/auth"
	"github.com/AntonioMuto/plof/backend/internal/game"
	"github.com/AntonioMuto/plof/backend/internal/platform/httpx"
	"github.com/AntonioMuto/plof/backend/internal/play"
)

// Handlers espone la sfida giornaliera sotto /v1 (rotte autenticate).
type Handlers struct{ Service *Service }

// Routes registra le rotte (spec §12). {day} è AAAA-MM-GG oppure "today".
func (h *Handlers) Routes(r chi.Router) {
	r.Get("/daily", httpx.H(h.status))
	r.Post("/daily/start", httpx.H(h.start))
	r.Get("/daily/{day}/leaderboard", httpx.H(h.leaderboard))
	r.Get("/daily/{day}/recap/vs-top", httpx.H(h.vsTop))
	r.Post("/daily/{day}/replay", httpx.H(h.replay))
}

func lang(r *http.Request) game.Lang {
	l := game.Lang(r.URL.Query().Get("lang"))
	if l == "" {
		l = game.Italian
	}
	return l
}

func (h *Handlers) day(r *http.Request) (time.Time, error) {
	d := chi.URLParam(r, "day")
	if d == "today" {
		return h.Service.today(), nil
	}
	return ParseDay(d)
}

func (h *Handlers) status(w http.ResponseWriter, r *http.Request) error {
	st, err := h.Service.Status(r.Context(), auth.UserID(r.Context()), lang(r))
	if err != nil {
		return apiErr(err)
	}
	httpx.JSON(w, http.StatusOK, st)
	return nil
}

func (h *Handlers) start(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Lang game.Lang `json:"lang"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	v, err := h.Service.Start(r.Context(), auth.UserID(r.Context()), req.Lang)
	if err != nil {
		return apiErr(err)
	}
	httpx.JSON(w, http.StatusOK, v)
	return nil
}

func (h *Handlers) leaderboard(w http.ResponseWriter, r *http.Request) error {
	day, err := h.day(r)
	if err != nil {
		return apiErr(err)
	}
	scope := r.URL.Query().Get("scope")
	switch scope {
	case "":
		scope = "all"
	case "all", "friends":
	default:
		return httpx.E(http.StatusBadRequest, "BAD_REQUEST", "scope must be all or friends")
	}
	offset := 0
	if o := r.URL.Query().Get("offset"); o != "" {
		if offset, err = strconv.Atoi(o); err != nil || offset < 0 {
			return httpx.E(http.StatusBadRequest, "BAD_REQUEST", "invalid offset")
		}
	}
	b, err := h.Service.Leaderboard(r.Context(), auth.UserID(r.Context()), day, lang(r), scope, offset)
	if err != nil {
		return apiErr(err)
	}
	httpx.JSON(w, http.StatusOK, b)
	return nil
}

func (h *Handlers) vsTop(w http.ResponseWriter, r *http.Request) error {
	day, err := h.day(r)
	if err != nil {
		return apiErr(err)
	}
	v, err := h.Service.VsTop(r.Context(), auth.UserID(r.Context()), day, lang(r))
	if err != nil {
		return apiErr(err)
	}
	httpx.JSON(w, http.StatusOK, v)
	return nil
}

func (h *Handlers) replay(w http.ResponseWriter, r *http.Request) error {
	day, err := h.day(r)
	if err != nil {
		return apiErr(err)
	}
	var req struct {
		Lang game.Lang `json:"lang"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	v, err := h.Service.Replay(r.Context(), auth.UserID(r.Context()), day, req.Lang)
	if err != nil {
		return apiErr(err)
	}
	httpx.JSON(w, http.StatusCreated, v)
	return nil
}

func apiErr(err error) error {
	for _, m := range []struct {
		err    error
		status int
		code   string
	}{
		{ErrLangUnavailable, http.StatusServiceUnavailable, "LANG_UNAVAILABLE"},
		{play.ErrLangUnavailable, http.StatusServiceUnavailable, "LANG_UNAVAILABLE"},
		{ErrAlreadyPlayed, http.StatusConflict, "DAILY_ALREADY_PLAYED"},
		{ErrNotPlayed, http.StatusConflict, "DAILY_NOT_PLAYED"},
		{ErrDayInvalid, http.StatusBadRequest, "DAY_INVALID"},
		{ErrNotArchived, http.StatusConflict, "DAILY_NOT_ARCHIVED"},
	} {
		if errors.Is(err, m.err) {
			return httpx.E(m.status, m.code, "%v", err)
		}
	}
	return err
}
