package shop

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/AntonioMuto/plof/backend/internal/auth"
	"github.com/AntonioMuto/plof/backend/internal/platform/httpx"
	"github.com/AntonioMuto/plof/backend/internal/wallet"
)

// Handlers espone negozio e inventario sotto /v1 (rotte autenticate).
type Handlers struct{ Service *Service }

// Routes registra le rotte (spec §12).
func (h *Handlers) Routes(r chi.Router) {
	r.Get("/shop/catalog", httpx.H(h.catalog))
	r.Post("/shop/buy", httpx.H(h.buy))
	r.Get("/me/inventory", httpx.H(h.inventory))
	r.Post("/me/equip", httpx.H(h.equip))
}

func (h *Handlers) catalog(w http.ResponseWriter, r *http.Request) error {
	c, err := h.Service.Catalog(r.Context(), auth.UserID(r.Context()))
	if err != nil {
		return apiErr(err)
	}
	httpx.JSON(w, http.StatusOK, c)
	return nil
}

func (h *Handlers) buy(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		ItemID string `json:"item_id"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	p, err := h.Service.Buy(r.Context(), auth.UserID(r.Context()), req.ItemID)
	if err != nil {
		return apiErr(err)
	}
	httpx.JSON(w, http.StatusOK, p)
	return nil
}

func (h *Handlers) inventory(w http.ResponseWriter, r *http.Request) error {
	inv, err := h.Service.Inventory(r.Context(), auth.UserID(r.Context()))
	if err != nil {
		return apiErr(err)
	}
	httpx.JSON(w, http.StatusOK, inv)
	return nil
}

func (h *Handlers) equip(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Slot   string `json:"slot"`
		ItemID string `json:"item_id"` // vuoto: torna al predefinito
	}
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	inv, err := h.Service.Equip(r.Context(), auth.UserID(r.Context()), req.Slot, req.ItemID)
	if err != nil {
		return apiErr(err)
	}
	httpx.JSON(w, http.StatusOK, inv)
	return nil
}

func apiErr(err error) error {
	for _, m := range []struct {
		err    error
		status int
		code   string
	}{
		{ErrItemNotFound, http.StatusNotFound, "ITEM_NOT_FOUND"},
		{ErrNotForSale, http.StatusConflict, "ITEM_NOT_FOR_SALE"},
		{ErrOwned, http.StatusConflict, "ITEM_OWNED"},
		{ErrNotOwned, http.StatusForbidden, "ITEM_NOT_OWNED"},
		{ErrSlotInvalid, http.StatusBadRequest, "SLOT_INVALID"},
		{ErrWrongCategory, http.StatusBadRequest, "ITEM_WRONG_SLOT"},
		{wallet.ErrInsufficient, http.StatusConflict, "RUBIES_INSUFFICIENT"},
	} {
		if errors.Is(err, m.err) {
			return httpx.E(m.status, m.code, "%v", err)
		}
	}
	return err
}
