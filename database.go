package main

import (
	"database/sql"
	"os"
	"path/filepath"
)

func initDB(db *sql.DB) error {
	if err := os.MkdirAll(filepath.Dir(dbPath()), 0755); err != nil { return err }
	_, err := db.Exec(`
CREATE TABLE IF NOT EXISTS settings (key TEXT PRIMARY KEY, value TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS payments (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	payment_id TEXT UNIQUE,
	user_id TEXT NOT NULL,
	plan_key TEXT NOT NULL,
	status TEXT NOT NULL DEFAULT 'pending',
	expires_at DATETIME,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS vip_members (
	user_id TEXT PRIMARY KEY,
	expires_at DATETIME
);`)
	return err
}
func dbPath() string { if p:=os.Getenv("DATABASE_PATH"); p!="" { return p }; return "./data/vip.db" }
func setting(db *sql.DB, key, fallback string) string {
	var value string
	if err:=db.QueryRow("SELECT value FROM settings WHERE key=?",key).Scan(&value); err!=nil { return fallback }
	return value
}
func setSetting(db *sql.DB, key, value string) error {
	_,err:=db.Exec("INSERT INTO settings(key,value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value",key,value)
	return err
}
