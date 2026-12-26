package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/mo-taki/kondate/backend/internal/domain/inventory"
	"github.com/mo-taki/kondate/backend/internal/usecase"
)

// リクエストの本文の上限。食材の登録などには十分な大きさ
const maxBodyBytes = 1 << 20 // 1MB

// writeJSON は v を JSON にしてレスポンスに書き込む。
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		// ヘッダはすでに送っているので、ステータスは変えられない。ログに残す
		slog.Error("レスポンスの書き込みに失敗", "err", err)
	}
}

type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// writeError はエラーを {"error": {"code", "message"}} の形で返す（docs/decisions/0008）。
func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorBody{Error: errorDetail{Code: code, Message: message}})
}

// writeUsecaseError は usecase が返したエラーを、種類に応じたステータスに変換して返す。
func writeUsecaseError(w http.ResponseWriter, r *http.Request, err error) {
	var verr *inventory.ValidationError
	switch {
	case errors.As(err, &verr):
		writeError(w, http.StatusBadRequest, "validation_error", verr.Message)
	case errors.Is(err, usecase.ErrConflict):
		writeError(w, http.StatusConflict, "conflict", err.Error())
	case errors.Is(err, usecase.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", err.Error())
	default:
		// 中身は利用者に見せず、ログにだけ残す
		slog.Error("リクエストの処理に失敗", "method", r.Method, "path", r.URL.Path, "err", err)
		writeError(w, http.StatusInternalServerError, "internal", "サーバでエラーが発生しました")
	}
}

// decodeJSON はリクエストの本文を v に読み込む。読めなければ 400 を返して false を返す。
// 知らない項目があればエラーにする（項目名の打ち間違いを検出するため）。
func decodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "JSON を読めません: "+err.Error())
		return false
	}
	// 1つ目の JSON の後ろに、余分なデータがないこと
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid_request", "JSON の後ろに余分なデータがあります")
		return false
	}
	return true
}
