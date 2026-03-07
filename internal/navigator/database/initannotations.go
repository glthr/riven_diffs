package database

import "github.com/jmoiron/sqlx"

func createAnnotationsTable(db *sqlx.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS annotations (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			filename TEXT NOT NULL,
			view_mode TEXT NOT NULL,
			annotation_type TEXT NOT NULL,
			coordinates TEXT NOT NULL,
			description TEXT,
			color TEXT DEFAULT '#ff0000',
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL,
			FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
		)
	`)
	return err
}
