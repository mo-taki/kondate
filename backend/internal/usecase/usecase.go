// Package usecase はトランザクションの境界を持ち、domain と store を組み合わせる（docs/decisions/0004）。
package usecase

import "errors"

// httpapi が store を知らなくて済むよう、usecase の層でエラーの種類をそろえる。
var (
	// ErrConflict は、すでに同じものがあることを表す（例: 同じ名前の食材マスタ）。
	ErrConflict = errors.New("すでに存在します")
	// ErrNotFound は、対象が見つからないことを表す。
	ErrNotFound = errors.New("見つかりません")
)
