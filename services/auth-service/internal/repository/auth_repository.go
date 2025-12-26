package repository

import (
	"time"
	"hola/services/auth-service/internal/models"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type AuthRepository struct {
	db *sqlx.DB
}

func NewAuthRepository(db *sqlx.DB) *AuthRepository {
	return &AuthRepository{db: db}
}

func (r *AuthRepository) CreateAuthCredential(userID uuid.UUID, passwordHash string) (*models.AuthCredential, error) {
	query := `
		INSERT INTO auth_credentials (user_id, password_hash)
		VALUES ($1, $2)
		RETURNING id, user_id, password_hash, created_at
	`
	
	var cred models.AuthCredential
	err := r.db.Get(&cred, query, userID, passwordHash)
	if err != nil {
		return nil, err
	}
	
	return &cred, nil
}

func (r *AuthRepository) GetAuthCredentialByUserID(userID uuid.UUID) (*models.AuthCredential, error) {
	query := `
		SELECT id, user_id, password_hash, created_at
		FROM auth_credentials
		WHERE user_id = $1
	`
	
	var cred models.AuthCredential
	err := r.db.Get(&cred, query, userID)
	if err != nil {
		return nil, err
	}
	
	return &cred, nil
}

func (r *AuthRepository) CreateEmailVerificationToken(token string, userID uuid.UUID, expiresAt time.Time) error {
	query := `
		INSERT INTO email_verification_tokens (token, user_id, expires_at)
		VALUES ($1, $2, $3)
	`
	
	_, err := r.db.Exec(query, token, userID, expiresAt)
	return err
}

func (r *AuthRepository) GetEmailVerificationToken(token string) (*models.EmailVerificationToken, error) {
	query := `
		SELECT token, user_id, expires_at, used
		FROM email_verification_tokens
		WHERE token = $1
	`
	
	var emailToken models.EmailVerificationToken
	err := r.db.Get(&emailToken, query, token)
	if err != nil {
		return nil, err
	}
	
	return &emailToken, nil
}

