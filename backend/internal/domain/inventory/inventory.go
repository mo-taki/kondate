// Package inventory は食材マスタと在庫ロットの型と、入力のルールを持つ。DBを知らない。
package inventory

import "fmt"

// Storage は保存状態。
type Storage string

const (
	StorageFridge  Storage = "fridge"
	StorageFreezer Storage = "freezer"
	StorageRoom    Storage = "room"
)

// Valid は s が決められた保存状態のどれかであるかを返す。
func (s Storage) Valid() bool {
	switch s {
	case StorageFridge, StorageFreezer, StorageRoom:
		return true
	}
	return false
}

// Units は選べる単位の一覧（docs/decisions/0008）。
var Units = []string{"g", "ml", "個", "本", "枚", "パック", "袋"}

func validUnit(u string) bool {
	for _, v := range Units {
		if u == v {
			return true
		}
	}
	return false
}

// ValidationError は入力がルールに合わないことを表す。Field は JSON の項目名。
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

func invalid(field, msg string) *ValidationError {
	return &ValidationError{Field: field, Message: msg}
}
