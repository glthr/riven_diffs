package database

import "github.com/jmoiron/sqlx"

type Store struct {
	db *sqlx.DB
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}
