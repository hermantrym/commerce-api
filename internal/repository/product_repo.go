package repository

import (
	"errors"

	"github.com/hermantrym/commerce-api/internal/entity"
	"gorm.io/gorm"
)

// ProductRepository defines the interface for product data access.
type ProductRepository interface {
	Create(product *entity.Product) error
	FindAll(limit, offset int) ([]entity.Product, error)
	FindByID(id string) (*entity.Product, error)
	FindBySlug(slug string) (*entity.Product, error)
	Update(product *entity.Product) error
	Delete(id string) error
}

// productRepo is the concrete implementation using GORM.
type productRepo struct {
	db *gorm.DB
}

// NewProductRepository creates a new instance of productRepo.
func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepo{db: db}
}

// Create inserts a new product along with its images and category associations.
func (r *productRepo) Create(product *entity.Product) error {
	return r.db.Create(product).Error
}

// FindAll retrieves a list of products with pagination support.
// It preloads Images and Categories relations.
func (r *productRepo) FindAll(limit, offset int) ([]entity.Product, error) {
	var products []entity.Product
	err := r.db.Preload("Images").
		Preload("Categories").
		Limit(limit).
		Offset(offset).
		Find(&products).Error

	if err != nil {
		return nil, err
	}
	return products, nil
}

// FindByID retrieves a single product by UUID.
func (r *productRepo) FindByID(id string) (*entity.Product, error) {
	var product entity.Product
	err := r.db.Preload("Images").
		Preload("Categories").
		First(&product, "id = ?", id).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &product, nil
}

// FindBySlug retrieves a single product by its unique slug.
func (r *productRepo) FindBySlug(slug string) (*entity.Product, error) {
	var product entity.Product
	err := r.db.Preload("Images").
		Preload("Categories").
		First(&product, "slug = ?", slug).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &product, nil
}

// Update modifies an existing product.
func (r *productRepo) Update(product *entity.Product) error {
	return r.db.Save(product).Error
}

// Delete performs a soft delete on a product (sets deleted_at timestamp).
func (r *productRepo) Delete(id string) error {
	return r.db.Delete(&entity.Product{}, "id = ?", id).Error
}
