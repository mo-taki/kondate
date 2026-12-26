// Package httpapi は HTTP リクエストの解釈とレスポンスを担当する。
package httpapi

import (
	"net/http"

	"github.com/mo-taki/kondate/backend/internal/usecase"
)

// Deps はハンドラが使うユースケース。
type Deps struct {
	Ingredients *usecase.Ingredients
}

// NewRouter は API のルーティングを組み立てて返す。
func NewRouter(d Deps) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", handleHealth)

	ing := &ingredientHandler{uc: d.Ingredients}
	mux.HandleFunc("GET /api/ingredients", ing.list)
	mux.HandleFunc("POST /api/ingredients", ing.create)
	return mux
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
