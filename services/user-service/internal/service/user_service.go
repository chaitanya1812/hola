package service

import (
	"errors"
	"hola/services/user-service/internal/models"
	"hola/services/user-service/internal/repository"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) CreateUser(email string) (*models.User, error) {
	// Validate email (basic validation)
	if email == "" {
		return nil, errors.New("email is required")
	}

	// Check if user already exists (ignore "not found" error)
	existing, err := s.repo.GetUserByEmail(email)
	if err == nil && existing != nil {
		return nil, errors.New("user with this email already exists")
	}
	// If err != nil, user doesn't exist, which is what we want

	// Create new user
	user, err := s.repo.CreateUser(email)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) GetUserByEmail(email string) (*models.User, error) {
	if email == "" {
		return nil, errors.New("email is required")
	}

	user, err := s.repo.GetUserByEmail(email)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) GetUserByID(id string) (*models.User, error) {
	if id == "" {
		return nil, errors.New("user id is required")
	}

	userID, err := models.ParseUUID(id)
	if err != nil {
		return nil, errors.New("invalid user id format")
	}

	user, err := s.repo.GetUserByID(userID)
	if err != nil {
		return nil, err
	}

	return user, nil
}

