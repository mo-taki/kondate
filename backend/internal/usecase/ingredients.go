package usecase

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/mo-taki/kondate/backend/internal/domain/inventory"
	"github.com/mo-taki/kondate/backend/internal/store"
)

// Ingredients は食材マスタのユースケース。
type Ingredients struct {
	db  *sql.DB
	now func() time.Time
}

// NewIngredients は Ingredients を作る。now は現在時刻を返す関数（テストで固定するため）。
func NewIngredients(db *sql.DB, now func() time.Time) *Ingredients {
	return &Ingredients{db: db, now: now}
}

// List は食材マスタを登録順で返す。読み取りだけなのでトランザクションは使わない（0007）。
func (u *Ingredients) List(ctx context.Context) ([]inventory.Ingredient, error) {
	return store.ListIngredients(ctx, u.db)
}

// Create は入力をチェックして食材マスタを登録する。
// 入力が不正なら *inventory.ValidationError、同じ名前があれば ErrConflict を返す。
// 1文の INSERT だけなので、トランザクションは使わない。
func (u *Ingredients) Create(ctx context.Context, in inventory.IngredientInput) (inventory.Ingredient, error) {
	ing, err := inventory.NewIngredient(in)
	if err != nil {
		return inventory.Ingredient{}, err
	}
	id, err := store.InsertIngredient(ctx, u.db, ing, u.now())
	if errors.Is(err, store.ErrDuplicate) {
		return inventory.Ingredient{}, fmt.Errorf("食材マスタ %q: %w", ing.Name, ErrConflict)
	}
	if err != nil {
		return inventory.Ingredient{}, err
	}
	ing.ID = id
	return ing, nil
}
