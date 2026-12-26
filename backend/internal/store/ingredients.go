package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/mo-taki/kondate/backend/internal/domain/inventory"
)

const ingredientColumns = `id, name, unit, step, display_unit, amount_per_display_unit,
  fridge_days, freezer_days, room_days, default_storage`

// ListIngredients は食材マスタを登録順（IDの順）で返す。0件なら空のスライスを返す。
func ListIngredients(ctx context.Context, q DBTX) ([]inventory.Ingredient, error) {
	rows, err := q.QueryContext(ctx, `SELECT `+ingredientColumns+` FROM ingredients ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("食材マスタの一覧を取得できない: %w", err)
	}
	defer rows.Close()

	list := []inventory.Ingredient{}
	for rows.Next() {
		ing, err := scanIngredient(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, ing)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("食材マスタの一覧を読めない: %w", err)
	}
	return list, nil
}

// InsertIngredient は食材マスタを挿入し、ID を返す。同じ名前があれば ErrDuplicate を返す。
func InsertIngredient(ctx context.Context, q DBTX, ing inventory.Ingredient, now time.Time) (int64, error) {
	ts := now.UTC().Format(time.RFC3339)
	res, err := q.ExecContext(ctx, `
INSERT INTO ingredients (name, unit, step, display_unit, amount_per_display_unit,
  fridge_days, freezer_days, room_days, default_storage, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		ing.Name, ing.Unit, ing.Step, ing.DisplayUnit, ing.AmountPerDisplayUnit,
		ing.FridgeDays, ing.FreezerDays, ing.RoomDays, string(ing.DefaultStorage), ts, ts)
	if err != nil {
		if isUniqueViolation(err) {
			return 0, ErrDuplicate
		}
		return 0, fmt.Errorf("食材マスタを挿入できない: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("挿入した食材マスタの ID を取得できない: %w", err)
	}
	return id, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanIngredient(s scanner) (inventory.Ingredient, error) {
	var (
		ing                                  inventory.Ingredient
		displayUnit                          sql.NullString
		amountPer, fridge, freezer, roomDays sql.NullInt64
		storage                              string
	)
	if err := s.Scan(&ing.ID, &ing.Name, &ing.Unit, &ing.Step, &displayUnit, &amountPer,
		&fridge, &freezer, &roomDays, &storage); err != nil {
		return inventory.Ingredient{}, fmt.Errorf("食材マスタを読めない: %w", err)
	}
	if displayUnit.Valid {
		ing.DisplayUnit = &displayUnit.String
	}
	ing.AmountPerDisplayUnit = intPtr(amountPer)
	ing.FridgeDays = intPtr(fridge)
	ing.FreezerDays = intPtr(freezer)
	ing.RoomDays = intPtr(roomDays)
	ing.DefaultStorage = inventory.Storage(storage)
	return ing, nil
}

func intPtr(n sql.NullInt64) *int {
	if !n.Valid {
		return nil
	}
	v := int(n.Int64)
	return &v
}
