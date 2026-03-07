package database

func (s *Store) GetAnnotatedImages(viewMode string) ([]string, error) {
	rows, err := s.db.Query(`
		SELECT DISTINCT a.filename
		FROM annotations a
		WHERE a.view_mode = ?
		ORDER BY a.filename ASC
	`, viewMode)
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
