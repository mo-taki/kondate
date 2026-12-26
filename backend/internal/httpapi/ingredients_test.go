package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mo-taki/kondate/backend/internal/store"
	"github.com/mo-taki/kondate/backend/internal/usecase"
)

// newTestRouter は一時SQLiteまで本物をつないだルーターを返す。
func newTestRouter(t *testing.T) http.Handler {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	if err := store.Migrate(t.Context(), db); err != nil {
		t.Fatalf("store.Migrate: %v", err)
	}
	now := func() time.Time { return time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC) }
	return NewRouter(Deps{
		Ingredients: usecase.NewIngredients(db, now),
	})
}

// do はリクエストを投げて、レスポンスを返す。
func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// decode はレスポンスの本文を v に読み込む。
func decode(t *testing.T, rec *httptest.ResponseRecorder, v any) {
	t.Helper()
	if err := json.Unmarshal(rec.Body.Bytes(), v); err != nil {
		t.Fatalf("本文を JSON として読めない: %v（本文: %s）", err, rec.Body.String())
	}
}

// assertError はエラーのステータスと code を確かめる。
func assertError(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, wantCode string) {
	t.Helper()
	if rec.Code != wantStatus {
		t.Fatalf("status = %d, want %d（本文: %s）", rec.Code, wantStatus, rec.Body.String())
	}
	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	decode(t, rec, &body)
	if body.Error.Code != wantCode {
		t.Errorf("error.code = %q, want %q", body.Error.Code, wantCode)
	}
	if body.Error.Message == "" {
		t.Error("error.message が空")
	}
}

type ingredientsResponse struct {
	Ingredients []struct {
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
	} `json:"ingredients"`
}

const cabbage = `{
  "name": "キャベツ", "unit": "g", "step": 300,
  "displayUnit": "玉", "amountPerDisplayUnit": 1200,
  "fridgeDays": 14, "freezerDays": 30, "roomDays": null,
  "defaultStorage": "fridge"
}`

// I1: 正しい値で登録すると201。一覧に含まれる
func TestIngredients_Create(t *testing.T) {
	h := newTestRouter(t)

	rec := do(t, h, http.MethodPost, "/api/ingredients", cabbage)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201（本文: %s）", rec.Code, rec.Body.String())
	}
	var created struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	decode(t, rec, &created)
	if created.ID == 0 || created.Name != "キャベツ" {
		t.Errorf("登録結果 = %+v", created)
	}

	rec = do(t, h, http.MethodGet, "/api/ingredients", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("一覧の status = %d", rec.Code)
	}
	var list ingredientsResponse
	decode(t, rec, &list)
	if len(list.Ingredients) != 1 {
		t.Fatalf("一覧の件数 = %d, want 1", len(list.Ingredients))
	}
	got := list.Ingredients[0]
	if got.ID != created.ID || got.Name != "キャベツ" || got.Unit != "g" || got.Step != 300 ||
		got.DisplayUnit == nil || *got.DisplayUnit != "玉" ||
		got.AmountPerDisplayUnit == nil || *got.AmountPerDisplayUnit != 1200 ||
		got.FridgeDays == nil || *got.FridgeDays != 14 ||
		got.FreezerDays == nil || *got.FreezerDays != 30 ||
		got.RoomDays != nil || got.DefaultStorage != "fridge" {
		t.Errorf("一覧の内容が登録した値と違う: %+v", got)
	}
}

// 400 の代表: 入力チェックに引っかかると validation_error
func TestIngredients_CreateValidationError(t *testing.T) {
	h := newTestRouter(t)
	rec := do(t, h, http.MethodPost, "/api/ingredients",
		`{"name": "  ", "unit": "g", "step": 50, "defaultStorage": "fridge"}`)
	assertError(t, rec, http.StatusBadRequest, "validation_error")
}

// I9: 同じ名前で登録すると409（前後に空白を付けても同じ名前として扱う）
func TestIngredients_CreateDuplicateName(t *testing.T) {
	h := newTestRouter(t)
	if rec := do(t, h, http.MethodPost, "/api/ingredients", cabbage); rec.Code != http.StatusCreated {
		t.Fatalf("1件目の status = %d", rec.Code)
	}

	rec := do(t, h, http.MethodPost, "/api/ingredients",
		`{"name": " キャベツ　", "unit": "g", "step": 100, "defaultStorage": "fridge"}`)
	assertError(t, rec, http.StatusConflict, "conflict")
}

// I10: 一覧は登録順（IDの順）
func TestIngredients_ListOrder(t *testing.T) {
	h := newTestRouter(t)
	names := []string{"豚こま", "キャベツ", "あじ"}
	for _, n := range names {
		body := `{"name": "` + n + `", "unit": "g", "step": 50, "defaultStorage": "fridge"}`
		if rec := do(t, h, http.MethodPost, "/api/ingredients", body); rec.Code != http.StatusCreated {
			t.Fatalf("%s の登録 status = %d", n, rec.Code)
		}
	}

	var list ingredientsResponse
	decode(t, do(t, h, http.MethodGet, "/api/ingredients", ""), &list)
	if len(list.Ingredients) != len(names) {
		t.Fatalf("件数 = %d, want %d", len(list.Ingredients), len(names))
	}
	for i, n := range names {
		if list.Ingredients[i].Name != n {
			t.Errorf("%d 番目 = %q, want %q", i, list.Ingredients[i].Name, n)
		}
	}
}

// C1: 壊れた JSON は400
func TestIngredients_CreateBrokenJSON(t *testing.T) {
	h := newTestRouter(t)
	rec := do(t, h, http.MethodPost, "/api/ingredients", `{"name": "キャベツ",`)
	assertError(t, rec, http.StatusBadRequest, "invalid_request")
}

// C2: 知らない項目を含む JSON は400（項目名の打ち間違いを検出する）
func TestIngredients_CreateUnknownField(t *testing.T) {
	h := newTestRouter(t)
	rec := do(t, h, http.MethodPost, "/api/ingredients",
		`{"name": "キャベツ", "unit": "g", "stepp": 50, "defaultStorage": "fridge"}`)
	assertError(t, rec, http.StatusBadRequest, "invalid_request")
}

// C3: 0件のときの一覧は、null ではなく空の配列
func TestIngredients_ListEmpty(t *testing.T) {
	h := newTestRouter(t)
	rec := do(t, h, http.MethodGet, "/api/ingredients", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if got, want := rec.Body.String(), `{"ingredients":[]}`+"\n"; got != want {
		t.Errorf("本文 = %q, want %q", got, want)
	}
}
