package database

import "log"

func (s *Store) AddAnnotation(annotation *Annotation) error {
	_, err := s.db.Exec(`
		INSERT INTO annotations (user_id, filename, view_mode, annotation_type, coordinates, description, color, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, annotation.UserID, annotation.Filename, annotation.ViewMode, annotation.AnnotationType, annotation.Coordinates,
		annotation.Description, annotation.Color, annotation.CreatedAt, annotation.UpdatedAt)
	return err
}

func (s *Store) UpdateAnnotation(annotation *Annotation) error {
	_, err := s.db.Exec(`
		UPDATE annotations 
		SET coordinates = ?, description = ?, color = ?, updated_at = ?
		WHERE id = ?
	`, annotation.Coordinates, annotation.Description, annotation.Color,
		annotation.UpdatedAt, annotation.ID)
	return err
}

func (s *Store) DeleteAnnotation(id int) error {
	_, err := s.db.Exec(`DELETE FROM annotations WHERE id = ?`, id)
	return err
}

func (s *Store) GetAnnotationsForImage(filename, viewMode string) ([]Annotation, error) {
	rows, err := s.db.Query(`
		SELECT a.id, a.user_id, u.username, u.color, a.filename, a.view_mode, a.annotation_type, 
		       a.coordinates, a.description, a.color, a.created_at, a.updated_at
		FROM annotations a
		JOIN users u ON a.user_id = u.id
		WHERE a.filename = ? AND a.view_mode = ?
		ORDER BY a.created_at ASC
	`, filename, viewMode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var annotations []Annotation
	for rows.Next() {
		var annotation Annotation
		var userColor string
		err := rows.Scan(&annotation.ID, &annotation.UserID, &annotation.Username, &userColor,
			&annotation.Filename, &annotation.ViewMode, &annotation.AnnotationType,
			&annotation.Coordinates, &annotation.Description,
			&annotation.Color, &annotation.CreatedAt, &annotation.UpdatedAt)
		if err != nil {
			return nil, err
		}

		annotation.Color = userColor
		comments, err := s.GetCommentsForAnnotation(annotation.ID)
		if err != nil {
			log.Printf("Failed to load comments for annotation %d: %v", annotation.ID, err)
		} else {
			annotation.Comments = comments
		}

		annotations = append(annotations, annotation)
	}

	return annotations, rows.Err()
}
