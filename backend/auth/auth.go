package auth

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const SessionDuration = 7 * 24 * time.Hour

type User struct {
	ID        int
	Email     string
	Role      string
	FirstName string
	LastName  string
}

func VerifyPassword(conn *sql.DB, email, password string) (*User, error) {
	var u User
	var hash string
	err := conn.QueryRow(
		`SELECT id, email, role, first_name, last_name, password_hash
		 FROM users WHERE email = $1`,
		email,
	).Scan(&u.ID, &u.Email, &u.Role, &u.FirstName, &u.LastName, &hash)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("invalid credentials")
	}
	if err != nil {
		return nil, fmt.Errorf("looking up user: %w", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}
	return &u, nil
}

func CreateSession(conn *sql.DB, userID int) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generating session id: %w", err)
	}
	id := base64.URLEncoding.EncodeToString(b)

	_, err := conn.Exec(
		`INSERT INTO sessions (id, user_id, expires_at)
		 VALUES ($1, $2, $3)`,
		id, userID, time.Now().Add(SessionDuration),
	)
	if err != nil {
		return "", fmt.Errorf("inserting session: %w", err)
	}
	return id, nil
}

func LookupSession(conn *sql.DB, id string) (*User, error) {
	var u User
	err := conn.QueryRow(
		`SELECT u.id, u.email, u.role, u.first_name, u.last_name
		 FROM sessions s
		 JOIN users u ON u.id = s.user_id
		 WHERE s.id = $1 AND s.expires_at > NOW()`,
		id,
	).Scan(&u.ID, &u.Email, &u.Role, &u.FirstName, &u.LastName)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("session not found or expired")
	}
	if err != nil {
		return nil, fmt.Errorf("looking up session: %w", err)
	}
	return &u, nil
}

func DeleteSession(conn *sql.DB, id string) error {
	_, err := conn.Exec(`DELETE FROM sessions WHERE id = $1`, id)
	return err
}