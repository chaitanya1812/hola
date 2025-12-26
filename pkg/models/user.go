package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID            uuid.UUID `db:"id" json:"id"`
	Email         string    `db:"email" json:"email"`
	EmailVerified bool      `db:"email_verified" json:"email_verified"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
}

// ParseUUID parses a string UUID and returns an error if invalid
func ParseUUID(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}

