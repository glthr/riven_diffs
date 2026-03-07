package database

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

func generateSessionID() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func (s *Store) CreateSession(userID int) (*Session, error) {
	sessionID, err := generateSessionID()
	if err != nil {
		return nil, err
	}

	now := time.Now()
	session := &Session{
		ID:        sessionID,
		UserID:    userID,
		CreatedAt: now,
		ExpiresAt: now.Add(24 * time.Hour),
	}

	_, err = s.db.Exec(`
		INSERT INTO sessions (id, user_id, created_at, expires_at)
		VALUES (?, ?, ?, ?)
	`, session.ID, session.UserID, session.CreatedAt, session.ExpiresAt)

	if err != nil {
		return nil, err
	}

	return session, nil
}

func (s *Store) GetSession(sessionID string) (*Session, *User, error) {
	session := &Session{}
	user := &User{}

	err := s.db.QueryRow(`
		SELECT s.id, s.user_id, s.created_at, s.expires_at,
		       u.id, u.username, u.color, u.created_at, u.last_login
		FROM sessions s
		JOIN users u ON s.user_id = u.id
		WHERE s.id = ? AND s.expires_at > ?
	`, sessionID, time.Now()).Scan(
		&session.ID, &session.UserID, &session.CreatedAt, &session.ExpiresAt,
		&user.ID, &user.Username, &user.Color, &user.CreatedAt, &user.LastLogin,
	)

	if err != nil {
		return nil, nil, err
	}

	return session, user, nil
}

func (s *Store) DeleteSession(sessionID string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE id = ?`, sessionID)
	return err
}
