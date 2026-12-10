package profile

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/AntonioMuto/plof/backend/internal/auth"
	"github.com/AntonioMuto/plof/backend/internal/platform/httpx"
)

// Handlers espone i profili sotto /v1 (rotte autenticate).
type Handlers struct{ Service *Service }

// Routes registra le rotte (spec §12, Profili). {id} può essere "me".
func (h *Handlers) Routes(r chi.Router) {
	r.Get("/users/{id}/profile", httpx.H(h.profile))
	r.Get("/users/{id}/head-to-head", httpx.H(h.headToHead))
	r.Get("/users/{id}/matches", httpx.H(h.matches))
	r.Get("/leaderboards/rating", httpx.H(h.leaderboard))
	r.Get("/me/progress", httpx.H(h.progress))
}

func (h *Handlers) progress(w http.ResponseWriter, r *http.Request) error {
	p, err := h.Service.Progress(r.Context(), auth.UserID(r.Context()))
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, p)
	return nil
}

func target(r *http.Request) (viewer, id string) {
	viewer = auth.UserID(r.Context())
	id = chi.URLParam(r, "id")
	if id == "me" {
		id = viewer
	}
	return viewer, id
}

func (h *Handlers) profile(w http.ResponseWriter, r *http.Request) error {
	viewer, id := target(r)
	p, err := h.Service.Get(r.Context(), viewer, id)
	if err != nil {
		return apiErr(err)
	}
	httpx.JSON(w, http.StatusOK, p)
	return nil
}

func (h *Handlers) headToHead(w http.ResponseWriter, r *http.Request) error {
	viewer, id := target(r)
	if viewer == id {
		return httpx.E(http.StatusBadRequest, "SELF_NOT_ALLOWED", "head-to-head with yourself")
	}
	hh, err := h.Service.HeadToHead(r.Context(), viewer, id)
	if err != nil {
		return apiErr(err)
	}
	httpx.JSON(w, http.StatusOK, hh)
	return nil
}

func (h *Handlers) matches(w http.ResponseWriter, r *http.Request) error {
	viewer, id := target(r)
	limit := 10
	if l := r.URL.Query().Get("limit"); l != "" {
		n, err := strconv.Atoi(l)
		if err != nil || n < 1 || n > 50 {
			return httpx.E(http.StatusBadRequest, "BAD_REQUEST", "limit must be 1-50")
		}
		limit = n
	}
	ms, err := h.Service.Matches(r.Context(), viewer, id, limit)
	if err != nil {
		return apiErr(err)
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"matches": ms})
	return nil
}

func apiErr(err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return httpx.E(http.StatusNotFound, "USER_NOT_FOUND", "user not found")
	case errors.Is(err, ErrPrivate):
		return httpx.E(http.StatusForbidden, "PROFILE_PRIVATE", "profile visible to friends only")
	}
	return err
}

func (h *Handlers) leaderboard(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	lang := q.Get("lang")
	if lang == "" {
		lang = "it"
	}
	if lang != "it" && lang != "en" {
		return httpx.E(http.StatusBadRequest, "LANG_INVALID", "language must be it or en")
	}
	scope := q.Get("scope")
	switch scope {
	case "":
		scope = "all"
	case "all", "friends":
	default:
		return httpx.E(http.StatusBadRequest, "BAD_REQUEST", "scope must be all or friends")
	}
	offset := 0
	if o := q.Get("offset"); o != "" {
		n, err := strconv.Atoi(o)
		if err != nil || n < 0 {
			return httpx.E(http.StatusBadRequest, "BAD_REQUEST", "invalid offset")
		}
		offset = n
	}
	b, err := h.Service.Leaderboard(r.Context(), auth.UserID(r.Context()), lang, scope, offset)
	if err != nil {
		return apiErr(err)
	}
	httpx.JSON(w, http.StatusOK, b)
	return nil
}
