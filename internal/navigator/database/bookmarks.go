package database

import "database/sql"

func (s *Store) AddBookmark(bookmark *Bookmark) error {
	_, err := s.db.Exec(`
		INSERT OR REPLACE INTO bookmarks (user_id, filename, view_mode, reason, created_at)
		VALUES (?, ?, ?, ?, ?)
	`, bookmark.UserID, bookmark.Filename, bookmark.ViewMode, bookmark.Reason, bookmark.CreatedAt)
	return err
}

func (s *Store) RemoveBookmark(userID int, filename, viewMode string) error {
	_, err := s.db.Exec(`
		DELETE FROM bookmarks WHERE user_id = ? AND filename = ? AND view_mode = ?
	`, userID, filename, viewMode)
	return err
}

func (s *Store) IsBookmarked(userID int, filename, viewMode string) (bool, error) {
	var count int
	err := s.db.QueryRow(`
		SELECT COUNT(*) FROM bookmarks WHERE user_id = ? AND filename = ? AND view_mode = ?
	`, userID, filename, viewMode).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *Store) GetBookmarkDetails(userID int, filename, viewMode string) (*Bookmark, error) {
	var bookmark Bookmark
	err := s.db.QueryRow(`
		SELECT b.id, b.user_id, u.username, b.filename, b.view_mode, b.reason, b.created_at
		FROM bookmarks b
		JOIN users u ON b.user_id = u.id
		WHERE b.user_id = ? AND b.filename = ? AND b.view_mode = ?
	`, userID, filename, viewMode).Scan(
		&bookmark.ID, &bookmark.UserID, &bookmark.Username,
		&bookmark.Filename, &bookmark.ViewMode, &bookmark.Reason, &bookmark.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &bookmark, nil
}

func (s *Store) GetBookmarksForUser(userID int, viewMode string) ([]Bookmark, error) {
	rows, err := s.db.Query(`
		SELECT b.id, b.user_id, u.username, b.filename, b.view_mode, b.reason, b.created_at
		FROM bookmarks b
		JOIN users u ON b.user_id = u.id
		WHERE b.user_id = ? AND b.view_mode = ?
		ORDER BY b.created_at DESC
	`, userID, viewMode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookmarks []Bookmark
	for rows.Next() {
		var bookmark Bookmark
		err := rows.Scan(&bookmark.ID, &bookmark.UserID, &bookmark.Username,
			&bookmark.Filename, &bookmark.ViewMode, &bookmark.Reason, &bookmark.CreatedAt)
		if err != nil {
			return nil, err
		}
		bookmarks = append(bookmarks, bookmark)
	}

	return bookmarks, rows.Err()
}

func (s *Store) GetBookmarkedFilenames(userID int, viewMode string) ([]string, error) {
	rows, err := s.db.Query(`
		SELECT filename FROM bookmarks 
		WHERE user_id = ? AND view_mode = ?
		ORDER BY created_at DESC
	`, userID, viewMode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var filenames []string
	for rows.Next() {
		var filename string
		if err := rows.Scan(&filename); err != nil {
			return nil, err
		}
		filenames = append(filenames, filename)
	}

	return filenames, rows.Err()
}
