package store

import (
	"database/sql"
	"testing"
)

const testNow = "2026-12-24T00:00:00Z"

// insertIngredient は正しい値で食材を1件挿入し、その ID を返す。
func insertIngredient(t *testing.T, db *sql.DB, name string) int64 {
	t.Helper()
	res, err := db.Exec(`
INSERT INTO ingredients (name, unit, step, default_storage, created_at, updated_at)
VALUES (?, 'g', 50, 'fridge', ?, ?)`, name, testNow, testNow)
	if err != nil {
		t.Fatalf("食材の挿入: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("LastInsertId: %v", err)
	}
	return id
}

func insertLot(db *sql.DB, ingredientID int64, amount int, storage string) error {
	_, err := db.Exec(`
INSERT INTO stock_lots (ingredient_id, amount, storage, purchased_on, expires_on, created_at, updated_at)
VALUES (?, ?, ?, '2026-12-24', '2026-12-27', ?, ?)`, ingredientID, amount, storage, testNow, testNow)
	return err
}

// 正しい値なら挿入できること（下の各ケースの前提の確認）
func TestSchema_ValidInsert(t *testing.T) {
	db := openMigratedDB(t)
	id := insertIngredient(t, db, "豚こま")
	if err := insertLot(db, id, 300, "fridge"); err != nil {
		t.Fatalf("正しい値のロットが挿入できない: %v", err)
	}
}

// ケース4: 存在しない ingredient_id でロットを挿入するとエラー（外部キーが有効）
func TestSchema_LotRequiresExistingIngredient(t *testing.T) {
	db := openMigratedDB(t)
	if err := insertLot(db, 9999, 100, "fridge"); err == nil {
		t.Fatal("エラーになるはずが、挿入できた")
	}
}

// ケース5: amount が負の値、storage が不正な値ならエラー（CHECK 制約）
func TestSchema_LotCheckConstraints(t *testing.T) {
	tests := []struct {
		name    string
		amount  int
		storage string
	}{
		{name: "amount が負", amount: -1, storage: "fridge"},
		{name: "storage が不正", amount: 100, storage: "outside"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := openMigratedDB(t)
			id := insertIngredient(t, db, "鶏もも")
			if err := insertLot(db, id, tt.amount, tt.storage); err == nil {
				t.Fatal("エラーになるはずが、挿入できた")
			}
		})
	}
}

// ケース6: ロットが残っている食材マスタは削除できない（RESTRICT）
func TestSchema_IngredientDeleteRestricted(t *testing.T) {
	db := openMigratedDB(t)
	id := insertIngredient(t, db, "キャベツ")
	if err := insertLot(db, id, 1200, "fridge"); err != nil {
		t.Fatalf("ロットの挿入: %v", err)
	}

	if _, err := db.Exec(`DELETE FROM ingredients WHERE id = ?`, id); err == nil {
		t.Fatal("エラーになるはずが、削除できた")
	}
}

// ケース7: display_unit だけを入れて amount_per_display_unit が NULL ならエラー（CHECK 制約）
func TestSchema_DisplayUnitRequiresAmount(t *testing.T) {
	db := openMigratedDB(t)
	_, err := db.Exec(`
INSERT INTO ingredients (name, unit, step, display_unit, amount_per_display_unit, default_storage, created_at, updated_at)
VALUES ('白菜', 'g', 100, '玉', NULL, 'fridge', ?, ?)`, testNow, testNow)
	if err == nil {
		t.Fatal("エラーになるはずが、挿入できた")
	}
}
