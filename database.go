package main

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

// ファイル(vaullet.db)はリポジトリにコミットせず、ローカルに自動生成されます。
func InitDB() *sql.DB {
	db, err := sql.Open("sqlite", "vaullet.db")
	if err != nil {
		log.Fatal("データベースの接続に失敗しました: ", err)
	}

	db.SetMaxOpenConns(1)

	// 家計簿の1記録 = entries
	query := `
		PRAGMA foreign_keys = ON;
		
		CREATE TABLE IF NOT EXISTS accounts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE,
			initial_balance INTEGER NOT NULL DEFAULT 0,
			sort_order INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS categories (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		kind TEXT NOT NULL CHECK(kind IN ('income','expense')),
		color TEXT NOT NULL DEFAULT '#8884d8',
		sort_order INTEGER NOT NULL DEFAULT 0,
		created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(name, kind)
	);

		CREATE TABLE IF NOT EXISTS entries (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			kind TEXT NOT NULL CHECK(kind IN('income','expense','transfer')),
			account_id INTEGER NOT NULL REFERENCES accounts(id),
			to_account_id INTEGER REFERENCES accounts(id),
			category_id INTEGER REFERENCES categories(id),
			subcategory TEXT,
			title TEXT NOT NULL,
			memo TEXT,
			amount INTEGER NOT NULL CHECK(amount > 0),
			date TEXT NOT NULL,
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
		CREATE INDEX IF NOT EXISTS idx_entries_date ON entries(date);
		CREATE INDEX IF NOT EXISTS idx_entries_category ON entries(category_id);
		CREATE INDEX IF NOT EXISTS idx_entries_account ON entries(account_id);
	`

	// SQL文をdbに送信して実行
	_, err = db.Exec(query)
	if err != nil {
		log.Fatal("テーブルの作成に失敗しました: ", err)
	}
	log.Println("データベースの初期化が完了しました")
	return db
}
