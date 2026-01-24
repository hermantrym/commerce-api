package repository

import (
	"errors"

	"github.com/hermantrym/commerce-api/internal/entity"
	"gorm.io/gorm"
)

// OrderRepository defines the interface for order data access.
type OrderRepository interface {
	Create(order *entity.Order) error
	FindByID(id string) (*entity.Order, error)
	FindByUserID(userID string) ([]entity.Order, error)
	Update(order *entity.Order) error
	AddHistory(history *entity.OrderHistory) error
}

type orderRepo struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderRepo{db: db}
}

// Create inserts a new order along with its items and initial history.
func (r *orderRepo) Create(order *entity.Order) error {
	// GORM handles the creation of nested structs (Items, Histories) automatically
	// if they are included in the Order struct.
	return r.db.Create(order).Error
}

// FindByID retrieves a single order with full details (Items, Product info, Histories, Payment).
func (r *orderRepo) FindByID(id string) (*entity.Order, error) {
	var order entity.Order
	err := r.db.
		Preload("User").
		Preload("Items").
		Preload("Items.Product").        // Load product details for each order item
		Preload("Items.Product.Images"). // Load product images for thumbnail
		Preload("Histories").            // Load timeline
		Preload("Payment").              // Load payment status
		First(&order, "id = ?", id).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &order, nil
}

// FindByUserID retrieves all orders for a specific user.
func (r *orderRepo) FindByUserID(userID string) ([]entity.Order, error) {
	var orders []entity.Order
	// We might not need full details for a list view, but let's preload basic info
	err := r.db.
		Preload("Items").
		Preload("Payment").
		Where("user_id = ?", userID).
		Order("created_at DESC"). // Newest orders first
		Find(&orders).Error

	return orders, err
}

// Update modifies order data (e.g., changing status).
func (r *orderRepo) Update(order *entity.Order) error {
	return r.db.Save(order).Error
}

// AddHistory inserts a new tracking history log for an order.
func (r *orderRepo) AddHistory(history *entity.OrderHistory) error {
	return r.db.Create(history).Error
}
