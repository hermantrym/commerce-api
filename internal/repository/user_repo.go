package repository

import (
	"errors"

	"github.com/hermantrym/commerce-api/internal/entity"
	"gorm.io/gorm"
)

// UserRepository defines the interface for user data access.
type UserRepository interface {
	Create(user *entity.User) error
	FindByEmail(email string) (*entity.User, error)
	FindByFirebaseUID(uid string) (*entity.User, error)
	FindByID(id string) (*entity.User, error)
	Update(user *entity.User) error
}

// userRepo is the concrete implementation using GORM.
type userRepo struct {
	db *gorm.DB
}

// NewUserRepository creates a new instance of userRepo.
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepo{db: db}
}

// Create inserts a new user into the database.
func (r *userRepo) Create(user *entity.User) error {
	return r.db.Create(user).Error
}

// FindByEmail searches for a user by their email address.
func (r *userRepo) FindByEmail(email string) (*entity.User, error) {
	var user entity.User
	if err := r.db.Where("email = ?", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// FindByFirebaseUID searches for a user by their Firebase UID (for SSO).
func (r *userRepo) FindByFirebaseUID(uid string) (*entity.User, error) {
	var user entity.User
	if err := r.db.Where("firebase_uid = ?", uid).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// FindByID searches for a user by their database UUID.
func (r *userRepo) FindByID(id string) (*entity.User, error) {
	var user entity.User
	if err := r.db.Where("id = ?", id).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// Update modifies existing user data.
func (r *userRepo) Update(user *entity.User) error {
	return r.db.Save(user).Error
}
