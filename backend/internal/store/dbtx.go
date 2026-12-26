package store

import (
	"context"
	"database/sql"
	"errors"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// DBTX は *sql.DB と *sql.Tx の両方が満たす interface（docs/decisions/0007）。
// 書き込みはトランザクション（*sql.Tx）で、読み取りだけなら *sql.DB で、と呼び出す側が選ぶ。
type DBTX interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

var (
	_ DBTX = (*sql.DB)(nil)
	_ DBTX = (*sql.Tx)(nil)
)

// ErrDuplicate は UNIQUE 制約に違反したことを表す。
var ErrDuplicate = errors.New("store: 重複している")

// isUniqueViolation は err が UNIQUE 制約の違反かどうかを返す。
func isUniqueViolation(err error) bool {
	var serr *sqlite.Error
	return errors.As(err, &serr) && serr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE
}
