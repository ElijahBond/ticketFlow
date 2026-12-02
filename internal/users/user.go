package users

import "errors"

type User struct {
	ID            int    `json:"id"`
	Display_name  string `json:"display_name"`
	Email         string `json:"email"`
	Password_hash string `json:"-"`
	Role          string `json:"role"`
}

type registerRequest struct {
	Display_name string `json:"display_name"`
	Email        string `json:"email"`
	Password     string `json:"password"`
	Role         string `json:"role"`
}

type SessionData struct {
	SessionID string `json:"session_id"`
	UserID    int    `json:"user_id"`
	Role      string `json:"role"`
}

var errUserNotFound = errors.New("user not found")
var errEmailAlreadyRegistered = errors.New("email already registered")
var errInvalidCredentials = errors.New("invalid email or password")
var ErrSessionNotExists error = errors.New("session not exists")
