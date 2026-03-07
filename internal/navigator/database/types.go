package database

import "time"

type User struct {
	ID        int        `json:"id"`
	Username  string     `json:"username"`
	Color     string     `json:"color"`
	CreatedAt time.Time  `json:"created_at"`
	LastLogin *time.Time `json:"last_login"`
}

type Session struct {
	ID        string    `json:"id"`
	UserID    int       `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

type Annotation struct {
	ID             int       `json:"id"`
	UserID         int       `json:"user_id"`
	Username       string    `json:"username,omitempty"`
	Filename       string    `json:"filename"`
	ViewMode       string    `json:"view_mode"`
	AnnotationType string    `json:"annotation_type"`
	Coordinates    string    `json:"coordinates"`
	Description    string    `json:"description"`
	Color          string    `json:"color"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	Comments       []Comment `json:"comments,omitempty"`
}

type Comment struct {
	ID               int       `json:"id"`
	AnnotationID     int       `json:"annotation_id"`
	UserID           int       `json:"user_id"`
	Username         string    `json:"username"`
	Comment          string    `json:"comment"`
	ImageData        []byte    `json:"-"`
	ImageFilename    string    `json:"image_filename,omitempty"`
	ImageContentType string    `json:"image_content_type,omitempty"`
	ImageURL         string    `json:"image_url,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

type Bookmark struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Username  string    `json:"username,omitempty"`
	Filename  string    `json:"filename"`
	ViewMode  string    `json:"view_mode"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}
