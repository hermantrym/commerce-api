package repository

import (
	"errors"

	"github.com/hermantrym/commerce-api/internal/entity"
	"gorm.io/gorm"
)

// CategoryRepository defines the interface for category data access.
type CategoryRepository interface {
	Create(category *entity.Category) error
	FindAll() ([]entity.Category, error)
	FindByID(id string) (*entity.Category, error)
	FindBySlug(slug string) (*entity.Category, error)
}

// categoryRepo is the concrete implementation using GORM.
type categoryRepo struct {
	db *gorm.DB
}

// NewCategoryRepository creates a new instance of categoryRepo.
func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &categoryRepo{db: db}
}

// Create inserts a new category into the database.
func (r *categoryRepo) Create(category *entity.Category) error {
	return r.db.Create(category).Error
}

// FindAll retrieves all categories, preloading their sub-categories (children).
func (r *categoryRepo) FindAll() ([]entity.Category, error) {
	var categories []entity.Category
	// Preload "Children" allows fetching the hierarchy tree (Root -> Sub-categories)
	// We only fetch root categories (ParentID IS NULL) to avoid duplicate trees
	if err := r.db.Preload("Children").Where("parent_id IS NULL").Find(&categories).Error; err != nil {
		return nil, err
	}
	return categories, nil
}

// FindByID retrieves a category by its UUID.
func (r *categoryRepo) FindByID(id string) (*entity.Category, error) {
	var category entity.Category
	if err := r.db.Preload("Children").First(&category, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &category, nil
}

// FindBySlug retrieves a category by its URL slug.
func (r *categoryRepo) FindBySlug(slug string) (*entity.Category, error) {
	var category entity.Category
	if err := r.db.Preload("Products").First(&category, "slug = ?", slug).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &category, nil
}
