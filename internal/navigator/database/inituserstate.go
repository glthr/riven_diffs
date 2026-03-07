package database

import (
	"log"

	"github.com/jmoiron/sqlx"
)

func createUserStateTable(db *sqlx.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS user_state (
			user_id INTEGER NOT NULL,
			view_mode TEXT NOT NULL,
			current_index INTEGER NOT NULL DEFAULT 0,
			updated_at DATETIME NOT NULL,
			PRIMARY KEY (user_id, view_mode),
			FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
		)
	`)
	if err != nil {
		log.Printf("Error creating user_state table: %v", err)
		return nil
	}
	log.Printf("User state table created/verified")
	return nil
}
