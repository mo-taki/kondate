package inventory

import (
	"errors"
	"strings"
	"testing"
)

func ptr[T any](v T) *T { return &v }

// validInput は正しい入力を返す。各ケースはここから1か所だけ変える。
func validInput() IngredientInput {
	return IngredientInput{
		Name:           "豚こま",
		Unit:           "g",
		Step:           50,
		FridgeDays:     ptr(3),
		DefaultStorage: StorageFridge,
	}
}

func TestNewIngredient(t *testing.T) {
	tests := []struct {
		name      string
		modify    func(in *IngredientInput)
		wantField string // 空なら成功を期待する
	}{
		{name: "正しい入力", modify: func(in *IngredientInput) {}},

		// 名前
		{name: "名前が空", modify: func(in *IngredientInput) { in.Name = "" }, wantField: "name"},
		{name: "名前が半角空白だけ", modify: func(in *IngredientInput) { in.Name = "   " }, wantField: "name"},
		{name: "名前が全角空白だけ", modify: func(in *IngredientInput) { in.Name = "　　" }, wantField: "name"},
		{name: "名前が50文字（日本語）", modify: func(in *IngredientInput) { in.Name = strings.Repeat("あ", 50) }},
		{name: "名前が51文字（日本語）", modify: func(in *IngredientInput) { in.Name = strings.Repeat("あ", 51) }, wantField: "name"},

		// 単位
		{name: "単位が一覧にない", modify: func(in *IngredientInput) { in.Unit = "kg" }, wantField: "unit"},
		{name: "単位が空", modify: func(in *IngredientInput) { in.Unit = "" }, wantField: "unit"},

		// ステップ
		{name: "ステップが0", modify: func(in *IngredientInput) { in.Step = 0 }, wantField: "step"},
		{name: "ステップが1", modify: func(in *IngredientInput) { in.Step = 1 }},

		// 目安の表示単位
		{name: "表示単位だけある", modify: func(in *IngredientInput) { in.DisplayUnit = ptr("玉") }, wantField: "displayUnit"},
		{name: "表示単位の量だけある", modify: func(in *IngredientInput) { in.AmountPerDisplayUnit = ptr(1200) }, wantField: "displayUnit"},
		{name: "表示単位と量の両方がある", modify: func(in *IngredientInput) {
			in.DisplayUnit, in.AmountPerDisplayUnit = ptr("玉"), ptr(1200)
		}},
		{name: "表示単位が空白だけ", modify: func(in *IngredientInput) {
			in.DisplayUnit, in.AmountPerDisplayUnit = ptr(" "), ptr(1200)
		}, wantField: "displayUnit"},
		{name: "表示単位の量が0", modify: func(in *IngredientInput) {
			in.DisplayUnit, in.AmountPerDisplayUnit = ptr("玉"), ptr(0)
		}, wantField: "amountPerDisplayUnit"},

		// 期限日数
		{name: "冷蔵の期限日数が負", modify: func(in *IngredientInput) { in.FridgeDays = ptr(-1) }, wantField: "fridgeDays"},
		{name: "冷凍の期限日数が負", modify: func(in *IngredientInput) { in.FreezerDays = ptr(-1) }, wantField: "freezerDays"},
		{name: "常温の期限日数が負", modify: func(in *IngredientInput) { in.RoomDays = ptr(-1) }, wantField: "roomDays"},
		{name: "期限日数が0", modify: func(in *IngredientInput) { in.FridgeDays = ptr(0) }},
		{name: "期限日数がすべて未指定", modify: func(in *IngredientInput) { in.FridgeDays = nil }},

		// 既定の保存状態
		{name: "既定の保存状態が不正", modify: func(in *IngredientInput) { in.DefaultStorage = "outside" }, wantField: "defaultStorage"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := validInput()
			tt.modify(&in)

			_, err := NewIngredient(in)

			if tt.wantField == "" {
				if err != nil {
					t.Fatalf("エラーにならないはずが: %v", err)
				}
				return
			}
			var verr *ValidationError
			if !errors.As(err, &verr) {
				t.Fatalf("ValidationError になるはずが: %v", err)
			}
			if verr.Field != tt.wantField {
				t.Errorf("Field = %q, want %q", verr.Field, tt.wantField)
			}
		})
	}
}

// 名前と表示単位は、前後の空白を取り除いて保持する
func TestNewIngredient_TrimsSpaces(t *testing.T) {
	in := validInput()
	in.Name = "　キャベツ "
	in.DisplayUnit, in.AmountPerDisplayUnit = ptr(" 玉 "), ptr(1200)

	got, err := NewIngredient(in)
	if err != nil {
		t.Fatalf("NewIngredient: %v", err)
	}
	if got.Name != "キャベツ" {
		t.Errorf("Name = %q, want %q", got.Name, "キャベツ")
	}
	if got.DisplayUnit == nil || *got.DisplayUnit != "玉" {
		t.Errorf("DisplayUnit = %v, want %q", got.DisplayUnit, "玉")
	}
}
