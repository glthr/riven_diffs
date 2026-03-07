package database

import (
	"database/sql"
	"time"
)

func (s *Store) GetUserCurrentIndex(userID int, viewMode string) (int, error) {
	var currentIndex int
	var err error

	retryErr := retryDBOperation(func() error {
		err = s.db.QueryRow(`
			SELECT current_index FROM user_state 
			WHERE user_id = ? AND view_mode = ?
		`, userID, viewMode).Scan(&currentIndex)
		return err
	}, 5)

	if err == sql.ErrNoRows {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if retryErr != nil {
		return 0, retryErr
	}
	return currentIndex, nil
}

func (s *Store) SetUserCurrentIndex(userID int, viewMode string, index int) error {
	return retryDBOperation(func() error {
		_, err := s.db.Exec(`
			INSERT OR REPLACE INTO user_state (user_id, view_mode, current_index, updated_at)
			VALUES (?, ?, ?, ?)
		`, userID, viewMode, index, time.Now())
		return err
	}, 5)
}
