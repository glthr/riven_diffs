package database

import "fmt"

func (s *Store) AddComment(comment *Comment) error {
	_, err := s.db.Exec(`
		INSERT INTO annotation_comments (annotation_id, user_id, comment, image_data, image_filename, image_content_type, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, comment.AnnotationID, comment.UserID, comment.Comment, comment.ImageData,
		comment.ImageFilename, comment.ImageContentType, comment.CreatedAt)
	return err
}

func (s *Store) GetCommentsForAnnotation(annotationID int) ([]Comment, error) {
	rows, err := s.db.Query(`
		SELECT c.id, c.annotation_id, c.user_id, u.username, c.comment, 
		       c.image_filename, c.image_content_type, c.created_at
		FROM annotation_comments c
		JOIN users u ON c.user_id = u.id
		WHERE c.annotation_id = ?
		ORDER BY c.created_at ASC
	`, annotationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []Comment
	for rows.Next() {
		var comment Comment
		err := rows.Scan(&comment.ID, &comment.AnnotationID, &comment.UserID,
			&comment.Username, &comment.Comment, &comment.ImageFilename,
			&comment.ImageContentType, &comment.CreatedAt)
		if err != nil {
			return nil, err
		}

		if comment.ImageFilename != "" {
			comment.ImageURL = fmt.Sprintf("/api/comment-image/%d", comment.ID)
		}

		comments = append(comments, comment)
	}

	return comments, rows.Err()
}

func (s *Store) DeleteComment(commentID int) error {
	_, err := s.db.Exec(`DELETE FROM annotation_comments WHERE id = ?`, commentID)
	return err
}
