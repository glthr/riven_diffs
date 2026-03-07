package database

func (s *Store) GetCommentImage(commentID int) ([]byte, string, error) {
	var imageData []byte
	var contentType string
	err := s.db.QueryRow(`
		SELECT image_data, image_content_type 
		FROM annotation_comments 
		WHERE id = ? AND image_data IS NOT NULL
	`, commentID).Scan(&imageData, &contentType)
	if err != nil {
		return nil, "", err
	}
	return imageData, contentType, nil
}
