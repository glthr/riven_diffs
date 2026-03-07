package database

import (
	"log"

	"github.com/jmoiron/sqlx"
)

func logSchemaDetails(db *sqlx.DB) error {
	log.Printf("Verifying database schema...")

	rows, err := db.Query(`PRAGMA table_info(annotation_comments)`)
	if err == nil {
		log.Printf("annotation_comments table structure:")
		for rows.Next() {
			var cid int
			var name, dataType, defaultValue string
			var notNull, pk int
			rows.Scan(&cid, &name, &dataType, &notNull, &defaultValue, &pk)
			log.Printf("  - %s (%s)", name, dataType)
		}
		rows.Close()
	}

	rows, err = db.Query(`PRAGMA table_info(bookmarks)`)
	if err == nil {
		log.Printf("bookmarks table structure:")
		for rows.Next() {
			var cid int
			var name, dataType, defaultValue string
			var notNull, pk int
			rows.Scan(&cid, &name, &dataType, &notNull, &defaultValue, &pk)
			log.Printf("  - %s (%s)", name, dataType)
		}
		rows.Close()
	}

	return nil
}
