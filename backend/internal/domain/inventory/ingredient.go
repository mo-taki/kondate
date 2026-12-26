package inventory

import (
	"strings"
	"unicode/utf8"
)

const maxNameLength = 50

// Ingredient は食材マスタ。
type Ingredient struct {
	ID                   int64
	Name                 string
	Unit                 string
	Step                 int
	DisplayUnit          *string // 目安の表示単位（'玉' など）。nil = 目安なし
	AmountPerDisplayUnit *int    // 目安の単位1つあたりの量（Unit で）
	FridgeDays           *int    // nil = 目安なし
	FreezerDays          *int
	RoomDays             *int
	DefaultStorage       Storage
}

// IngredientInput は食材マスタを登録するときの入力。
type IngredientInput struct {
	Name                 string
	Unit                 string
	Step                 int
	DisplayUnit          *string
	AmountPerDisplayUnit *int
	FridgeDays           *int
	FreezerDays          *int
	RoomDays             *int
	DefaultStorage       Storage
}

// NewIngredient は入力をチェックし、前後の空白を取り除いた食材マスタを返す（ID は 0）。
// ルールに合わなければ *ValidationError を返す。最初に見つかった1つだけを返す。
func NewIngredient(in IngredientInput) (Ingredient, error) {
	name := strings.TrimSpace(in.Name) // 全角空白も取り除かれる
	if name == "" {
		return Ingredient{}, invalid("name", "名前を入力してください")
	}
	if utf8.RuneCountInString(name) > maxNameLength {
		return Ingredient{}, invalid("name", "名前は50文字以内にしてください")
	}
	if !validUnit(in.Unit) {
		return Ingredient{}, invalid("unit", "単位が一覧にありません")
	}
	if in.Step < 1 {
		return Ingredient{}, invalid("step", "ステップは1以上にしてください")
	}

	var displayUnit *string
	if (in.DisplayUnit == nil) != (in.AmountPerDisplayUnit == nil) {
		return Ingredient{}, invalid("displayUnit", "目安の表示単位とその量は、両方指定するか、両方省略してください")
	}
	if in.DisplayUnit != nil {
		du := strings.TrimSpace(*in.DisplayUnit)
		if du == "" {
			return Ingredient{}, invalid("displayUnit", "目安の表示単位を入力してください")
		}
		if *in.AmountPerDisplayUnit < 1 {
			return Ingredient{}, invalid("amountPerDisplayUnit", "目安の単位1つあたりの量は1以上にしてください")
		}
		displayUnit = &du
	}

	for _, d := range []struct {
		field string
		days  *int
	}{
		{"fridgeDays", in.FridgeDays},
		{"freezerDays", in.FreezerDays},
		{"roomDays", in.RoomDays},
	} {
		if d.days != nil && *d.days < 0 {
			return Ingredient{}, invalid(d.field, "期限日数は0以上にしてください")
		}
	}

	if !in.DefaultStorage.Valid() {
		return Ingredient{}, invalid("defaultStorage", "保存状態が不正です")
	}

	return Ingredient{
		Name:                 name,
		Unit:                 in.Unit,
		Step:                 in.Step,
		DisplayUnit:          displayUnit,
		AmountPerDisplayUnit: in.AmountPerDisplayUnit,
		FridgeDays:           in.FridgeDays,
		FreezerDays:          in.FreezerDays,
		RoomDays:             in.RoomDays,
		DefaultStorage:       in.DefaultStorage,
	}, nil
}
