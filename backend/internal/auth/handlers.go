package auth

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/AntonioMuto/plof/backend/internal/platform/httpx"
)

// Handlers espone le API di accesso e account.
type Handlers struct {
	Store      *Store
	Tokens     *Tokens
	Google     GoogleVerifier // nil: accesso Google non disponibile
	RefreshTTL time.Duration
	Dev        bool // abilita POST /auth/dev con qualunque nome (solo sviluppo)
	// TestLogin abilita POST /auth/dev fuori da dev (prove sulla VPS): l'app genera un
	// identificativo casuale lungo, così un account di prova non si indovina.
	TestLogin bool
	// AvatarAllowed, se presente, dice se l'utente possiede l'avatar (inventario, spec §7.4).
	AvatarAllowed func(ctx context.Context, userID, avatarID string) (bool, error)
}

// PublicRoutes sono le rotte senza autenticazione (sotto /v1).
func (h *Handlers) PublicRoutes(r chi.Router) {
	r.Post("/auth/google", httpx.H(h.loginGoogle))
	r.Post("/auth/refresh", httpx.H(h.refresh))
	r.Post("/auth/logout", httpx.H(h.logout))
	if h.Dev || h.TestLogin {
		r.Post("/auth/dev", httpx.H(h.loginDev))
	}
}

// Routes sono le rotte che richiedono l'access token (sotto /v1, dopo il middleware).
func (h *Handlers) Routes(r chi.Router) {
	r.Get("/me", httpx.H(h.me))
	r.Patch("/me", httpx.H(h.updateMe))
	r.Delete("/me", httpx.H(h.deleteMe))
}

type session struct {
	AccessToken     string    `json:"access_token"`
	AccessExpiresAt time.Time `json:"access_expires_at"`
	RefreshToken    string    `json:"refresh_token"`
	User            *User     `json:"user,omitempty"`
	Created         bool      `json:"created,omitempty"`
}

func (h *Handlers) loginGoogle(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		IDToken string `json:"id_token"`
		UILang  string `json:"ui_lang"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	if h.Google == nil {
		return httpx.E(http.StatusServiceUnavailable, "GOOGLE_UNAVAILABLE", "google sign-in not configured")
	}
	sub, err := h.Google.Verify(r.Context(), req.IDToken)
	if err != nil {
		return httpx.E(http.StatusUnauthorized, "GOOGLE_TOKEN_INVALID", "google id token rejected")
	}
	return h.login(w, r, sub, req.UILang)
}

// loginDev crea o ritrova un utente di prova senza Google. Solo con PLOF_ENV=dev.
func (h *Handlers) loginDev(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Name   string `json:"name"`
		UILang string `json:"ui_lang"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	if req.Name == "" {
		return httpx.E(http.StatusBadRequest, "BAD_REQUEST", "name required")
	}
	if !h.Dev && (len(req.Name) < 16 || len(req.Name) > 64) {
		return httpx.E(http.StatusBadRequest, "BAD_REQUEST", "name must be 16-64 characters")
	}
	return h.login(w, r, "dev:"+req.Name, req.UILang)
}

func (h *Handlers) login(w http.ResponseWriter, r *http.Request, sub, uiLang string) error {
	if !validLang(uiLang) {
		uiLang = "it"
	}
	u, created, err := h.Store.UserByGoogleSub(r.Context(), sub, uiLang)
	if err != nil {
		return err
	}
	s, err := h.newSession(r, u.ID)
	if err != nil {
		return err
	}
	s.User, s.Created = u, created
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	httpx.JSON(w, status, s)
	return nil
}

func (h *Handlers) newSession(r *http.Request, userID string) (*session, error) {
	access, exp, err := h.Tokens.Issue(userID)
	if err != nil {
		return nil, err
	}
	refresh, hash, err := newRefreshToken()
	if err != nil {
		return nil, err
	}
	if err := h.Store.SaveRefresh(r.Context(), userID, hash, time.Now().Add(h.RefreshTTL)); err != nil {
		return nil, err
	}
	return &session{AccessToken: access, AccessExpiresAt: exp, RefreshToken: refresh}, nil
}

func (h *Handlers) refresh(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	refresh, newHash, err := newRefreshToken()
	if err != nil {
		return err
	}
	uid, err := h.Store.RotateRefresh(r.Context(), hashRefresh(req.RefreshToken), newHash, time.Now().Add(h.RefreshTTL))
	switch {
	case errors.Is(err, ErrRefreshInvalid), errors.Is(err, ErrRefreshReuse):
		return httpx.E(http.StatusUnauthorized, "REFRESH_INVALID", "refresh token invalid, expired or already used")
	case err != nil:
		return err
	}
	access, exp, err := h.Tokens.Issue(uid)
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, session{AccessToken: access, AccessExpiresAt: exp, RefreshToken: refresh})
	return nil
}

func (h *Handlers) logout(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	if err := h.Store.RevokeRefresh(r.Context(), hashRefresh(req.RefreshToken)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *Handlers) me(w http.ResponseWriter, r *http.Request) error {
	u, err := h.Store.User(r.Context(), UserID(r.Context()))
	if errors.Is(err, ErrUserNotFound) {
		return httpx.ErrUnauthorized
	}
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, u)
	return nil
}

var (
	nicknameRe = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_.]{2,15}$`)
	avatarRe   = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)
)

func validLang(l string) bool { return l == "it" || l == "en" }

func (h *Handlers) updateMe(w http.ResponseWriter, r *http.Request) error {
	var p Patch
	if err := httpx.Decode(r, &p); err != nil {
		return err
	}
	switch {
	case p.Nickname != nil && !nicknameRe.MatchString(*p.Nickname):
		return httpx.E(http.StatusBadRequest, "NICKNAME_INVALID", "3-16 characters: letters, digits, '_' or '.', starting with a letter")
	case p.AvatarID != nil && !avatarRe.MatchString(*p.AvatarID):
		return httpx.E(http.StatusBadRequest, "AVATAR_INVALID", "invalid avatar id")
	case p.UILang != nil && !validLang(*p.UILang), p.GameLang != nil && !validLang(*p.GameLang):
		return httpx.E(http.StatusBadRequest, "LANG_INVALID", "language must be it or en")
	case p.BirthYear != nil && (*p.BirthYear < 1900 || *p.BirthYear > time.Now().Year()):
		return httpx.E(http.StatusBadRequest, "BIRTH_YEAR_INVALID", "invalid birth year")
	}
	if p.AvatarID != nil && h.AvatarAllowed != nil {
		ok, err := h.AvatarAllowed(r.Context(), UserID(r.Context()), *p.AvatarID)
		if err != nil {
			return err
		}
		if !ok {
			return httpx.E(http.StatusForbidden, "AVATAR_NOT_OWNED", "avatar not owned")
		}
	}
	u, err := h.Store.UpdateUser(r.Context(), UserID(r.Context()), p)
	switch {
	case errors.Is(err, ErrNicknameTaken):
		return httpx.E(http.StatusConflict, "NICKNAME_TAKEN", "nickname already taken")
	case errors.Is(err, ErrBirthYearLocked):
		return httpx.E(http.StatusConflict, "BIRTH_YEAR_LOCKED", "birth year already declared")
	case errors.Is(err, ErrUserNotFound):
		return httpx.ErrUnauthorized
	case err != nil:
		return err
	}
	httpx.JSON(w, http.StatusOK, u)
	return nil
}

func (h *Handlers) deleteMe(w http.ResponseWriter, r *http.Request) error {
	err := h.Store.DeleteUser(r.Context(), UserID(r.Context()))
	if errors.Is(err, ErrUserNotFound) {
		return httpx.ErrUnauthorized
	}
	if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
