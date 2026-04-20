package models

import "time"

type User struct {
	ID           string    `db:"id"`
	FullName     string    `db:"full_name"`
	Email        string    `db:"email"`
	PasswordHash string    `db:"password_hash"`
	PAN          string    `db:"pan"`
	Aadhaar      string    `db:"aadhaar"`
	Signature    string    `db:"signature"`
	CreatedAt    time.Time `db:"created_at"`
}

type SignupRequest struct {
	FullName  string `json:"full_name"`
	Email     string `json:"email"`
	Password  string `json:"password"`
	PAN       string `json:"pan"`
	Aadhaar   string `json:"aadhaar"`
	Signature string `json:"signature"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
