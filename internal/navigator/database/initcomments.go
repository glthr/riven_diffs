package database

import (
	"log"

	"github.com/jmoiron/sqlx"
)

func createCommentsTable(db *sqlx.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS annotation_comments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			annotation_id INTEGER NOT NULL,
			user_id INTEGER NOT NULL,
			comment TEXT NOT NULL,
			image_data BLOB,
			image_filename TEXT,
			image_content_type TEXT,
			created_at DATETIME NOT NULL,
			FOREIGN KEY (annotation_id) REFERENCES annotations (id) ON DELETE CASCADE,
			FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
		)
	`)
	return err
}

func ensureCommentImageColumns(db *sqlx.DB) error {
	_, err := db.Exec(`ALTER TABLE annotation_comments ADD COLUMN image_data BLOB`)
	if err != nil {
		log.Printf("Note: image_data column may already exist: %v", err)
	}

	_, err = db.Exec(`ALTER TABLE annotation_comments ADD COLUMN image_filename TEXT`)
	if err != nil {
		log.Printf("Note: image_filename column may already exist: %v", err)
	}

	_, err = db.Exec(`ALTER TABLE annotation_comments ADD COLUMN image_content_type TEXT`)
	if err != nil {
		log.Printf("Note: image_content_type column may already exist: %v", err)
	}
	return nil
}
