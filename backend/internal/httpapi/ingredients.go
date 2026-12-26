package httpapi

import (
	"net/http"

	"github.com/mo-taki/kondate/backend/internal/domain/inventory"
	"github.com/mo-taki/kondate/backend/internal/usecase"
)

type ingredientHandler struct {
	uc *usecase.Ingredients
}

// ingredientJSON は食材マスタの JSON の形（docs/decisions/0008）。
type ingredientJSON struct {
	ID                   int64   `json:"id"`
	Name                 string  `json:"name"`
	Unit                 string  `json:"unit"`
	Step                 int     `json:"step"`
	DisplayUnit          *string `json:"displayUnit"`
	AmountPerDisplayUnit *int    `json:"amountPerDisplayUnit"`
	FridgeDays           *int    `json:"fridgeDays"`
	FreezerDays          *int    `json:"freezerDays"`
	RoomDays             *int    `json:"roomDays"`
	DefaultStorage       string  `json:"defaultStorage"`
}

func toIngredientJSON(ing inventory.Ingredient) ingredientJSON {
	return ingredientJSON{
		ID:                   ing.ID,
		Name:                 ing.Name,
		Unit:                 ing.Unit,
		Step:                 ing.Step,
		DisplayUnit:          ing.DisplayUnit,
		AmountPerDisplayUnit: ing.AmountPerDisplayUnit,
		FridgeDays:           ing.FridgeDays,
		FreezerDays:          ing.FreezerDays,
		RoomDays:             ing.RoomDays,
		DefaultStorage:       string(ing.DefaultStorage),
	}
}

// createIngredientRequest は POST /api/ingredients の本文。
type createIngredientRequest struct {
	Name                 string  `json:"name"`
	Unit                 string  `json:"unit"`
	Step                 int     `json:"step"`
	DisplayUnit          *string `json:"displayUnit"`
	AmountPerDisplayUnit *int    `json:"amountPerDisplayUnit"`
	FridgeDays           *int    `json:"fridgeDays"`
	FreezerDays          *int    `json:"freezerDays"`
	RoomDays             *int    `json:"roomDays"`
	DefaultStorage       string  `json:"defaultStorage"`
}

// GET /api/ingredients
func (h *ingredientHandler) list(w http.ResponseWriter, r *http.Request) {
	list, err := h.uc.List(r.Context())
	if err != nil {
		writeUsecaseError(w, r, err)
		return
	}
	out := make([]ingredientJSON, 0, len(list))
	for _, ing := range list {
		out = append(out, toIngredientJSON(ing))
	}
	writeJSON(w, http.StatusOK, map[string]any{"ingredients": out})
}

// POST /api/ingredients
func (h *ingredientHandler) create(w http.ResponseWriter, r *http.Request) {
	var req createIngredientRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	ing, err := h.uc.Create(r.Context(), inventory.IngredientInput{
		Name:                 req.Name,
		Unit:                 req.Unit,
		Step:                 req.Step,
		DisplayUnit:          req.DisplayUnit,
		AmountPerDisplayUnit: req.AmountPerDisplayUnit,
		FridgeDays:           req.FridgeDays,
		FreezerDays:          req.FreezerDays,
		RoomDays:             req.RoomDays,
		DefaultStorage:       inventory.Storage(req.DefaultStorage),
	})
	if err != nil {
		writeUsecaseError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toIngredientJSON(ing))
}
