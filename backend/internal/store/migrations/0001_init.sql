-- フェーズ1のスキーマ（docs/decisions/0006）

CREATE TABLE ingredients (
  id                       INTEGER PRIMARY KEY,
  name                     TEXT    NOT NULL UNIQUE,
  unit                     TEXT    NOT NULL,                                -- 'g', 'ml', '個' など
  step                     INTEGER NOT NULL CHECK (step > 0),               -- ±1回の量
  display_unit             TEXT,                                            -- 目安の表示単位（'玉' など）。NULL = 目安なし
  amount_per_display_unit  INTEGER CHECK (amount_per_display_unit > 0),     -- 目安の単位1つあたりの量（unit で）
  fridge_days              INTEGER CHECK (fridge_days >= 0),                -- NULL = 目安なし
  freezer_days             INTEGER CHECK (freezer_days >= 0),
  room_days                INTEGER CHECK (room_days >= 0),
  default_storage          TEXT    NOT NULL CHECK (default_storage IN ('fridge', 'freezer', 'room')),
  is_template              INTEGER NOT NULL DEFAULT 0 CHECK (is_template IN (0, 1)),
  created_at               TEXT    NOT NULL,                                -- UTC, RFC 3339
  updated_at               TEXT    NOT NULL,
  -- 目安の表示単位とその量は、両方あるか両方ないかのどちらか
  CHECK ((display_unit IS NULL) = (amount_per_display_unit IS NULL))
);

CREATE TABLE stock_lots (
  id             INTEGER PRIMARY KEY,
  ingredient_id  INTEGER NOT NULL REFERENCES ingredients (id) ON DELETE RESTRICT,
  amount         INTEGER NOT NULL CHECK (amount >= 0),
  storage        TEXT    NOT NULL CHECK (storage IN ('fridge', 'freezer', 'room')),
  purchased_on   TEXT    NOT NULL,   -- 'YYYY-MM-DD'（日本時間の日付）
  expires_on     TEXT    NOT NULL,   -- 'YYYY-MM-DD'（日本時間の日付）
  created_at     TEXT    NOT NULL,   -- UTC, RFC 3339
  updated_at     TEXT    NOT NULL
);

-- 在庫の増減: 食材ごとに、期限の古い順にロットを読む
CREATE INDEX stock_lots_ingredient_expires ON stock_lots (ingredient_id, expires_on);
-- 一覧: 全ロットを期限の近い順に読む
CREATE INDEX stock_lots_expires ON stock_lots (expires_on);
