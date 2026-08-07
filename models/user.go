package models

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Password []byte `json:"-"`
}

type AuthRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
