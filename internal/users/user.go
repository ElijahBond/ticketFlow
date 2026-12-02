package users

type User struct {
	ID            int    `json:"id"`
	Display_name  string `json:"display_name"`
	Email         string `json:"email"`
	Password_hash string `json:"-"`
	Role          string `json:"role"`
}
