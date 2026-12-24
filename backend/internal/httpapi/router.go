// Package httpapi は HTTP リクエストの解釈とレスポンスを担当する。
package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// NewRouter は API のルーティングを組み立てて返す。
func NewRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", handleHealth)
	return mux
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// writeJSON は v を JSON にしてレスポンスに書き込む。
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		// ヘッダはすでに送っているので、ステータスは変えられない。ログに残す
		slog.Error("レスポンスの書き込みに失敗", "err", err)
	}
}
