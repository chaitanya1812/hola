package service

import (
	"errors"
	"hola/pkg/jwt"
	"hola/services/auth-service/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	authRepo   *repository.AuthRepository
	userClient *UserClient
}

func NewAuthService(authRepo *repository.AuthRepository, userClient *UserClient) *AuthService {
	return &AuthService{
		authRepo:   authRepo,
		userClient: userClient,
	}
}

type SignupResponse struct {
	UserID  string `json:"user_id"`
	Message string `json:"message"`
}

type LoginResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"` // in seconds
}

func (s *AuthService) Signup(email, password string) (*SignupResponse, error) {
	// Validate input
	if email == "" {
		return nil, errors.New("email is required")
	}
	if password == "" {
		return nil, errors.New("password is required")
	}

	// Call user-service to create user
	user, err := s.userClient.CreateUser(email)
	if err != nil {
		return nil, err
	}

	// Hash password
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	// Create auth credential
	_, err = s.authRepo.CreateAuthCredential(user.ID, string(passwordHash))
	if err != nil {
		return nil, errors.New("failed to create auth credentials")
	}

	return &SignupResponse{
		UserID:  user.ID.String(),
		Message: "signup successful",
	}, nil
}

func (s *AuthService) Login(email, password string) (*LoginResponse, error) {
	// Validate input
	if email == "" {
		return nil, errors.New("email is required")
	}
	if password == "" {
		return nil, errors.New("password is required")
	}

	// Get user from user-service
	user, err := s.userClient.GetUserByEmail(email)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	// Get auth credentials
	authCred, err := s.authRepo.GetAuthCredentialByUserID(user.ID)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	// Verify password
	err = bcrypt.CompareHashAndPassword([]byte(authCred.PasswordHash), []byte(password))
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	// Generate JWT token
	token, err := jwt.GenerateToken(user.ID.String(), user.Email)
	if err != nil {
		return nil, errors.New("failed to generate token")
	}

	return &LoginResponse{
		AccessToken: token,
		ExpiresIn:   1800, // 30 minutes in seconds
	}, nil
}
