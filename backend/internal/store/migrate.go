package store

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strconv"
	"strings"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

// Migrate は未適用のマイグレーションを番号順に適用する（docs/decisions/0007）。
// 適用済みの番号は PRAGMA user_version に記録する。
func Migrate(ctx context.Context, db *sql.DB) error {
	return migrate(ctx, db, migrationFS)
}

type migration struct {
	version int
	name    string
	sql     string
}

// migrate は fsys の migrations/NNNN_<題名>.sql を適用する。テストで差し替えられるよう fsys を受け取る。
func migrate(ctx context.Context, db *sql.DB, fsys fs.FS) error {
	migrations, err := loadMigrations(fsys)
	if err != nil {
		return err
	}

	var current int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&current); err != nil {
		return fmt.Errorf("現状の user_version を読めない: %w", err)
	}
	if current > len(migrations) {
		return fmt.Errorf("DBのバージョン %d が、このプログラムが知っている最新 %d より新しい", current, len(migrations))
	}

	for _, m := range migrations[current:] {
		if err := applyMigration(ctx, db, m); err != nil {
			return err
		}
	}
	return nil
}

// applyMigration は1つのマイグレーションを、1つのトランザクションで適用する。
func applyMigration(ctx context.Context, db *sql.DB, m migration) (err error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("マイグレーション %s: トランザクションを開始できない: %w", m.name, err)
	}
	defer func() {
		if err != nil {
			if rerr := tx.Rollback(); rerr != nil {
				err = fmt.Errorf("%w（ロールバックも失敗: %v）", err, rerr)
			}
		}
	}()

	if _, err := tx.ExecContext(ctx, m.sql); err != nil {
		return fmt.Errorf("マイグレーション %s を適用できない: %w", m.name, err)
	}
	// PRAGMA にはプレースホルダが使えない。値はファイル名から読んだ整数なので、埋め込んでも安全
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", m.version)); err != nil {
		return fmt.Errorf("マイグレーション %s: user_version を更新できない: %w", m.name, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("マイグレーション %s: コミットできない: %w", m.name, err)
	}
	return nil
}

// loadMigrations は migrations/*.sql を読み、番号順に並べて返す。
// 番号は 1 から欠けずに続いている必要がある。
func loadMigrations(fsys fs.FS) ([]migration, error) {
	files, err := fs.Glob(fsys, "migrations/*.sql")
	if err != nil {
		return nil, fmt.Errorf("マイグレーションの一覧を取得できない: %w", err)
	}

	migrations := make([]migration, 0, len(files))
	for _, f := range files {
		name := path.Base(f)
		prefix, _, ok := strings.Cut(name, "_")
		if !ok {
			return nil, fmt.Errorf("マイグレーションのファイル名が NNNN_<題名>.sql の形ではない: %s", name)
		}
		version, err := strconv.Atoi(prefix)
		if err != nil {
			return nil, fmt.Errorf("マイグレーションのファイル名の番号が読めない: %s: %w", name, err)
		}
		body, err := fs.ReadFile(fsys, f)
		if err != nil {
			return nil, fmt.Errorf("マイグレーション %s を読めない: %w", name, err)
		}
		migrations = append(migrations, migration{version: version, name: name, sql: string(body)})
	}

	sort.Slice(migrations, func(i, j int) bool { return migrations[i].version < migrations[j].version })
	for i, m := range migrations {
		if m.version != i+1 {
			return nil, fmt.Errorf("マイグレーションの番号が 1 から連続していない: %d 番目が %s", i+1, m.name)
		}
	}
	return migrations, nil
}
