package database

import "github.com/jmoiron/sqlx"

func createBookmarksTable(db *sqlx.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS bookmarks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			filename TEXT NOT NULL,
			view_mode TEXT NOT NULL,
			reason TEXT,
			created_at DATETIME NOT NULL,
			UNIQUE(user_id, filename, view_mode),
			FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
		)
	`)
	return err
}
