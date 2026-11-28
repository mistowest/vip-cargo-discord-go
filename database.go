package main

import (
 "database/sql"
 "os"
 "path/filepath"
)

func initDB(db *sql.DB) error {
 if err:=os.MkdirAll(filepath.Dir(dbPath()),0755);err!=nil{return err}
 stmts:=[]string{
 `CREATE TABLE IF NOT EXISTS settings (key TEXT PRIMARY KEY, value TEXT NOT NULL)`,
 `CREATE TABLE IF NOT EXISTS payments (
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 payment_id TEXT UNIQUE,
 external_reference TEXT UNIQUE,
 user_id TEXT NOT NULL,
 plan_key TEXT NOT NULL,
 status TEXT NOT NULL DEFAULT 'pending',
 role_granted INTEGER NOT NULL DEFAULT 0,
 created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
 )`,
 `CREATE TABLE IF NOT EXISTS vip_members (user_id TEXT PRIMARY KEY, expires_at DATETIME)`,
 `CREATE TABLE IF NOT EXISTS vip_entitlements (user_id TEXT NOT NULL, plan_key TEXT NOT NULL, expires_at DATETIME, PRIMARY KEY(user_id,plan_key))`,
 }
 for _,q:=range stmts {if _,err:=db.Exec(q);err!=nil{return err}}
 // Upgrade databases created by earlier versions.
 _,_ = db.Exec("ALTER TABLE payments ADD COLUMN external_reference TEXT")
 _,_ = db.Exec("ALTER TABLE payments ADD COLUMN role_granted INTEGER NOT NULL DEFAULT 0")
 _,_ = db.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_payments_external_reference ON payments(external_reference)")
 _,_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_payments_status ON payments(status)")
 return nil
}
func dbPath() string {if p:=os.Getenv("DATABASE_PATH");p!=""{return p};return "./data/vip.db"}
func setting(db *sql.DB,key,fallback string) string {var v string;if err:=db.QueryRow("SELECT value FROM settings WHERE key=?",key).Scan(&v);err!=nil{return fallback};return v}
func setSetting(db *sql.DB,key,value string) error {_,err:=db.Exec("INSERT INTO settings(key,value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value",key,value);return err}
