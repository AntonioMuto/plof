package play

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/AntonioMuto/plof/backend/internal/auth"
	"github.com/AntonioMuto/plof/backend/internal/game"
	"github.com/AntonioMuto/plof/backend/internal/platform/httpx"
)

// Handlers espone i round sotto /v1 (rotte autenticate).
type Handlers struct{ Service *Service }

// Routes registra le rotte.
func (h *Handlers) Routes(r chi.Router) {
	r.Post("/practice", httpx.H(h.start))
	r.Get("/plays/{id}", httpx.H(h.get))
	r.Post("/plays/{id}/place", httpx.H(h.place))
	r.Post("/plays/{id}/words", httpx.H(h.words))
	r.Post("/plays/{id}/finish", httpx.H(h.finish))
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
	httpx.JSON(w, http.StatusCreated, v)
	return nil
}

func (h *Handlers) get(w http.ResponseWriter, r *http.Request) error {
	v, err := h.Service.Get(r.Context(), auth.UserID(r.Context()), chi.URLParam(r, "id"))
	if err != nil {
		return apiErr(err)
	}
	httpx.JSON(w, http.StatusOK, v)
	return nil
}

func (h *Handlers) place(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Index  *int `json:"index"`
		Column int  `json:"column"`
		Auto   bool `json:"auto"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	if req.Index == nil {
		return httpx.E(http.StatusBadRequest, "BAD_REQUEST", "index required")
	}
	v, err := h.Service.Place(r.Context(), auth.UserID(r.Context()), chi.URLParam(r, "id"), *req.Index, req.Column, req.Auto)
	if err != nil {
		return apiErr(err)
	}
	// solo le pose che il client non conosce: quella confermata e le automatiche successive
	// (chi chiede la posa i conosce già tutte le precedenti). Senza, ogni risposta ripeterebbe
	// l'intera lista e il traffico di un round crescerebbe col quadrato delle pose.
	delta := v.Placements[:0:0]
	for _, p := range v.Placements {
		if p.Index >= *req.Index {
			delta = append(delta, p)
		}
	}
	v.Placements = delta
	v.Values = nil // il client li ha già dall'avvio
	httpx.JSON(w, http.StatusOK, v)
	return nil
}

func (h *Handlers) words(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Words []WordIn `json:"words"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	res, v, err := h.Service.Submit(r.Context(), auth.UserID(r.Context()), chi.URLParam(r, "id"), req.Words)
	if err != nil {
		return apiErr(err)
	}
	// risposta snella: niente percorsi e tempi (li ha mandati il client), niente griglia
	out := make([]WordOut, len(res))
	for i, s := range res {
		out[i] = WordOut{Word: s.Word, Verdict: s.Verdict, Reason: s.Reason, Points: s.Points}
	}
	httpx.JSON(w, http.StatusOK, SubmitOut{Results: out, Play: PlayBrief{
		Phase: v.Phase, Score: v.Score, WordsFound: v.WordsFound, LinkEndsAt: v.LinkEndsAt, ServerTime: v.ServerTime,
	}})
	return nil
}

func (h *Handlers) finish(w http.ResponseWriter, r *http.Request) error {
	res, err := h.Service.Finish(r.Context(), auth.UserID(r.Context()), chi.URLParam(r, "id"))
	if err != nil {
		return apiErr(err)
	}
	httpx.JSON(w, http.StatusOK, res)
	return nil
}

// apiErr traduce gli errori del servizio nei codici stabili delle API (spec §12).
func apiErr(err error) error {
	for _, m := range []struct {
		err    error
		status int
		code   string
	}{
		{ErrNotFound, http.StatusNotFound, "PLAY_NOT_FOUND"},
		{ErrLangUnavailable, http.StatusServiceUnavailable, "LANG_UNAVAILABLE"},
		{ErrWrongIndex, http.StatusConflict, "PLACEMENT_WRONG_INDEX"},
		{ErrColumnFull, http.StatusConflict, "COLUMN_FULL"},
		{ErrColumnInvalid, http.StatusBadRequest, "COLUMN_INVALID"},
		{ErrNotBuilding, http.StatusConflict, "BUILD_DONE"},
		{ErrNotLinking, http.StatusConflict, "NOT_LINKING"},
		{ErrRoundOver, http.StatusConflict, "ROUND_OVER"},
		{ErrTooManyWords, http.StatusBadRequest, "TOO_MANY_WORDS"},
	} {
		if errors.Is(err, m.err) {
			return httpx.E(m.status, m.code, "%v", err)
		}
	}
	return err
}
