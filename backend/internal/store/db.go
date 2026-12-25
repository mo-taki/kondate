// Package store は SQLite へのアクセスを担当する。
package store

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"

	_ "modernc.org/sqlite" // ドライバ "sqlite" を登録する
)

// Open は path の SQLite ファイルを、docs/decisions/0007 の接続設定で開く。
func Open(path string) (*sql.DB, error) {
	q := url.Values{}
	q.Add("_pragma", "foreign_keys(1)")    // 外部キーの制約を有効にする（SQLite は既定で無効）
	q.Add("_pragma", "journal_mode(WAL)")  // 書き込み中でも読み取りを待たせない
	q.Add("_pragma", "busy_timeout(5000)") // ロックが取れないとき、5秒まで待つ
	q.Set("_txlock", "immediate")          // トランザクションを書き込みロック付きで開始する
	dsn := "file:" + path + "?" + q.Encode()

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("DBを開けない: %w", err)
	}
	// sql.Open は接続を確認しないので、ここで実際につないで設定の誤りを検出する
	if err := db.PingContext(context.Background()); err != nil {
		if cerr := db.Close(); cerr != nil {
			return nil, fmt.Errorf("DBに接続できない: %w（Close も失敗: %v）", err, cerr)
		}
		return nil, fmt.Errorf("DBに接続できない: %w", err)
	}
	return db, nil
}
