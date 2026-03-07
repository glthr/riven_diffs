package navigator

import (
	"log"
	"net/http"
)

func (iv *ImageViewer) resolveRequestUser(r *http.Request) *User {
	user, err := iv.getUserFromRequest(r)
	if err != nil {
		log.Printf("Error getting user from request: %v", err)
		return &User{
			ID:       1,
			Username: "G",
		}
	}
	return user
}

func (iv *ImageViewer) withCurrentUser(user *User) func() {
	originalUser := iv.currentUser
	iv.currentUser = user
	return func() {
		iv.currentUser = originalUser
	}
}
