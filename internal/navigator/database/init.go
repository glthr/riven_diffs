package database

import "github.com/jmoiron/sqlx"

func initDatabase(db *sqlx.DB) error {
	if err := createUsersTable(db); err != nil {
		return err
	}
	if err := ensureUserColorColumn(db); err != nil {
		return err
	}
	if err := createSessionsTable(db); err != nil {
		return err
	}
	if err := createAnnotationsTable(db); err != nil {
		return err
	}
	if err := createCommentsTable(db); err != nil {
		return err
	}
	if err := ensureCommentImageColumns(db); err != nil {
		return err
	}
	if err := createBookmarksTable(db); err != nil {
		return err
	}
	if err := createUserStateTable(db); err != nil {
		return err
	}
	return logSchemaDetails(db)
}
