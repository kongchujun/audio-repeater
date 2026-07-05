package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"log"
	"os"

	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

var db *sql.DB

const schema = `
CREATE TABLE IF NOT EXISTS users (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	username      TEXT NOT NULL UNIQUE,
	password_hash TEXT NOT NULL,
	role          TEXT NOT NULL DEFAULT 'user',
	created_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS tracks (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	title      TEXT NOT NULL,
	mp3_file   TEXT NOT NULL,
	srt_file   TEXT NOT NULL,
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS sessions (
	token      TEXT PRIMARY KEY,
	user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	expires_at TIMESTAMP NOT NULL
);
`

func openDB(path string) error {
	var err error
	db, err = sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)")
	if err != nil {
		return err
	}
	// modernc.org/sqlite allows one writer; avoid SQLITE_BUSY from pooling.
	db.SetMaxOpenConns(1)
	_, err = db.Exec(schema)
	return err
}

// ensureAdmin creates the initial admin account on first run. The password
// comes from ADMIN_PASSWORD, or is generated and printed once.
func ensureAdmin() {
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM users WHERE role = 'admin'`).Scan(&n); err != nil {
		log.Fatal(err)
	}
	if n > 0 {
		return
	}
	username := os.Getenv("ADMIN_USERNAME")
	if username == "" {
		username = "admin"
	}
	password := os.Getenv("ADMIN_PASSWORD")
	generated := password == ""
	if generated {
		b := make([]byte, 8)
		rand.Read(b)
		password = hex.EncodeToString(b)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO users (username, password_hash, role) VALUES (?, ?, 'admin')`, username, string(hash)); err != nil {
		log.Fatal(err)
	}
	if generated {
		log.Printf("created admin account: username=%s password=%s (set ADMIN_USERNAME/ADMIN_PASSWORD in .env to control this)", username, password)
	} else {
		log.Printf("created admin account: username=%s (credentials from env/.env)", username)
	}
}
