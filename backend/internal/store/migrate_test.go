package store

import (
	"context"
	"io/fs"
	"testing"
	"testing/fstest"
)

// 埋め込まれているマイグレーションの数（= 最新の番号）
func embeddedMigrationCount(t *testing.T) int {
	t.Helper()
	files, err := fs.Glob(migrationFS, "migrations/*.sql")
	if err != nil {
		t.Fatalf("Glob: %v", err)
	}
	return len(files)
}

// ケース1: 空のDBに適用すると、テーブルができ、user_version が最新の番号になる
func TestMigrate_EmptyDB(t *testing.T) {
	db := openMigratedDB(t)

	for _, name := range []string{"ingredients", "stock_lots"} {
		if !tableExists(t, db, name) {
			t.Errorf("テーブル %s がない", name)
		}
	}
	if got, want := userVersion(t, db), embeddedMigrationCount(t); got != want {
		t.Errorf("user_version = %d, want %d", got, want)
	}
}

// ケース2: 2回続けて適用しても、エラーにならず、何も変わらない
func TestMigrate_Twice(t *testing.T) {
	db := openMigratedDB(t)
	before := userVersion(t, db)

	if err := Migrate(context.Background(), db); err != nil {
		t.Fatalf("2回目の Migrate: %v", err)
	}
	if got := userVersion(t, db); got != before {
		t.Errorf("user_version = %d, want %d（変わらないはず）", got, before)
	}
}

// ケース3: 途中のSQLが失敗するマイグレーションは、ロールバックされ、user_version も変わらない
func TestMigrate_FailureRollsBack(t *testing.T) {
	db := openTestDB(t)
	fsys := fstest.MapFS{
		"migrations/0001_ok.sql": {Data: []byte(`CREATE TABLE a (x INTEGER);`)},
		// 1文目は成功し、2文目が失敗する
		"migrations/0002_bad.sql": {Data: []byte(`
CREATE TABLE b (x INTEGER);
INSERT INTO no_such_table VALUES (1);
`)},
	}

	if err := migrate(context.Background(), db, fsys); err == nil {
		t.Fatal("エラーになるはずが、nil が返った")
	}

	if got := userVersion(t, db); got != 1 {
		t.Errorf("user_version = %d, want 1（0001 だけが適用済み）", got)
	}
	if !tableExists(t, db, "a") {
		t.Error("0001 のテーブル a がない")
	}
	if tableExists(t, db, "b") {
		t.Error("失敗した 0002 のテーブル b が残っている")
	}
}
