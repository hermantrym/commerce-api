package repository

import (
	"errors"

	"github.com/hermantrym/commerce-api/internal/entity"
	"gorm.io/gorm"
)

// CartRepository defines the interface for shopping cart data access.
type CartRepository interface {
	FindByUserID(userID string) ([]entity.CartItem, error)
	AddItem(item *entity.CartItem) error
	UpdateItem(item *entity.CartItem) error
	RemoveItem(id string) error
	ClearCart(userID string) error
	FindItem(userID, productID string) (*entity.CartItem, error)
}

type cartRepo struct {
	db *gorm.DB
}

func NewCartRepository(db *gorm.DB) CartRepository {
	return &cartRepo{db: db}
}

// FindByUserID retrieves all cart items for a specific user, including Product details.
func (r *cartRepo) FindByUserID(userID string) ([]entity.CartItem, error) {
	var items []entity.CartItem
	// Preload Product to display name/price in the cart UI
	// Preload Product.Images to show thumbnail in the cart
	err := r.db.Preload("Product").
		Preload("Product.Images").
		Where("user_id = ?", userID).
		Find(&items).Error

	return items, err
}

// FindItem checks if a specific product is already in the user's cart.
func (r *cartRepo) FindItem(userID, productID string) (*entity.CartItem, error) {
	var item entity.CartItem
	err := r.db.Where("user_id = ? AND product_id = ?", userID, productID).First(&item).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

// AddItem inserts a new item into the cart.
func (r *cartRepo) AddItem(item *entity.CartItem) error {
	return r.db.Create(item).Error
}

// UpdateItem updates the quantity of an existing cart item.
func (r *cartRepo) UpdateItem(item *entity.CartItem) error {
	return r.db.Save(item).Error
}

// RemoveItem deletes a specific item from the cart.
func (r *cartRepo) RemoveItem(id string) error {
	return r.db.Delete(&entity.CartItem{}, "id = ?", id).Error
}

// ClearCart removes all items from a user's cart (usually after checkout).
func (r *cartRepo) ClearCart(userID string) error {
	return r.db.Where("user_id = ?", userID).Delete(&entity.CartItem{}).Error
}
