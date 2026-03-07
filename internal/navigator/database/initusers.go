package database

import (
	"log"

	"github.com/jmoiron/sqlx"
)

func createUsersTable(db *sqlx.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT UNIQUE NOT NULL,
			color TEXT DEFAULT '#007acc',
			created_at DATETIME NOT NULL,
			last_login DATETIME
		)
	`)
	return err
}

func ensureUserColorColumn(db *sqlx.DB) error {
	_, err := db.Exec(`ALTER TABLE users ADD COLUMN color TEXT DEFAULT '#007acc'`)
	if err != nil {
		log.Printf("Note: color column may already exist: %v", err)
	}
	return nil
}
