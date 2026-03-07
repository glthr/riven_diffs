package navigator

import (
	"context"
	"net/http"
)

func (iv *ImageViewer) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_id")
		if err != nil {
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}

		_, user, err := iv.db.GetSession(cookie.Value)
		if err != nil {
			http.Error(w, "Invalid session", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), "user", user)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

func (iv *ImageViewer) getUserFromRequest(r *http.Request) (*User, error) {
	username := "User"

	user, err := iv.db.GetUserByUsername(username)
	if err == nil {
		return user, nil
	}

	user, err = iv.db.CreateUser(username, "auto-generated")
	if err != nil {
		return nil, err
	}

	return user, nil
}
