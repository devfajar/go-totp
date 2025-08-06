package models

import (
	"database/sql"
	"github.com/devfajar/go-totp/db"
)

type User struct {
	ID         string
	Email      string
	Password   string
	TOTPSecret sql.NullString
}

func GetUserByID(userID string) (*User, error) {
	var user User
	err := db.Conn.QueryRow("SELECT id, email, password, totp_secret FROM users WHERE id = ?", userID).
		Scan(&user.ID, &user.Email, &user.Password, &user.TOTPSecret)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func SetUserTOTPSecret(userID, secret string) error {
	_, err := db.Conn.Exec("UPDATE users SET totp_secret = ? WHERE id = ?", secret, userID)
	return err
}
