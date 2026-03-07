package database

import (
	"database/sql"
	"log"
	"time"
)

func (s *Store) CreateUser(username, password string) (*User, error) {
	var color string
	switch username {
	case "User":
		color = "#90EE90"
	default:
		color = "#28a745"
	}

	user := &User{
		Username:  username,
		Color:     color,
		CreatedAt: time.Now(),
	}

	var result sql.Result
	var err error

	retryErr := retryDBOperation(func() error {
		result, err = s.db.Exec(`
			INSERT INTO users (username, color, created_at)
			VALUES (?, ?, ?)
		`, user.Username, user.Color, user.CreatedAt)
		return err
	}, 5)

	if retryErr != nil {
		return nil, retryErr
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	user.ID = int(id)
	return user, nil
}

func (s *Store) GetUserByUsername(username string) (*User, error) {
	user := &User{}
	var err error

	retryErr := retryDBOperation(func() error {
		err = s.db.QueryRow(`
			SELECT id, username, color, created_at, last_login
			FROM users WHERE username = ?
		`, username).Scan(&user.ID, &user.Username, &user.Color, &user.CreatedAt, &user.LastLogin)
		return err
	}, 5)

	if retryErr != nil {
		return nil, retryErr
	}
	return user, nil
}

func (s *Store) AuthenticateUser(username, password string) (*User, error) {
	user, err := s.GetUserByUsername(username)
	if err != nil {
		return nil, err
	}

	_, err = s.db.Exec(`UPDATE users SET last_login = ? WHERE id = ?`, time.Now(), user.ID)
	if err != nil {
		log.Printf("Failed to update last login: %v", err)
	}

	return user, nil
}

func (s *Store) GetUserByID(userID int) (*User, error) {
	var user User
	err := s.db.QueryRow(`
		SELECT id, username, color, created_at, last_login
		FROM users WHERE id = ?
	`, userID).Scan(&user.ID, &user.Username, &user.Color, &user.CreatedAt, &user.LastLogin)

	if err != nil {
		return nil, err
	}

	return &user, nil
}
