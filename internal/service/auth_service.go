package service

import (
	"errors"

	"github.com/hermantrym/commerce-api/internal/entity"
	"github.com/hermantrym/commerce-api/internal/repository"
)

type AuthService interface {
	Register(user *entity.User) (*entity.User, error)
	LoginByFirebase(uid, email string) (*entity.User, error)
	GetUserProfile(id string) (*entity.User, error)
}

type authService struct {
	userRepo repository.UserRepository
}

func NewAuthService(userRepo repository.UserRepository) AuthService {
	return &authService{userRepo: userRepo}
}

// Register creates a new user if the email/firebase_uid doesn't exist.
func (s *authService) Register(user *entity.User) (*entity.User, error) {
	// Check if user already exists
	existingUser, err := s.userRepo.FindByEmail(user.Email)
	if err != nil {
		return nil, err
	}
	if existingUser != nil {
		return nil, errors.New("email already registered")
	}

	// Create user
	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

// LoginByFirebase handles the logic of finding a user by their Firebase UID.
// Ideally, if the user doesn't exist in our DB but valid in Firebase, we might want to auto-register them here.
func (s *authService) LoginByFirebase(uid, email string) (*entity.User, error) {
	user, err := s.userRepo.FindByFirebaseUID(uid)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.New("user not found, please register first")
	}

	return user, nil
}

func (s *authService) GetUserProfile(id string) (*entity.User, error) {
	return s.userRepo.FindByID(id)
}
