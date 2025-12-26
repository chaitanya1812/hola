package repository

import (
	"hola/services/user-service/internal/models"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type UserRepository struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) CreateUser(email string) (*models.User, error) {
	query := `
		INSERT INTO users (email, email_verified)
		VALUES ($1, $2)
		RETURNING id, email, email_verified, created_at
	`
	
	var user models.User
	err := r.db.Get(&user, query, email, false)
	if err != nil {
		return nil, err
	}
	
	return &user, nil
}

func (r *UserRepository) GetUserByEmail(email string) (*models.User, error) {
	query := `
		SELECT id, email, email_verified, created_at
		FROM users
		WHERE email = $1
	`
	
	var user models.User
	err := r.db.Get(&user, query, email)
	if err != nil {
		return nil, err
	}
	
	return &user, nil
}

func (r *UserRepository) GetUserByID(id uuid.UUID) (*models.User, error) {
	query := `
		SELECT id, email, email_verified, created_at
		FROM users
		WHERE id = $1
	`
	
	var user models.User
	err := r.db.Get(&user, query, id)
	if err != nil {
		return nil, err
	}
	
	return &user, nil
}

