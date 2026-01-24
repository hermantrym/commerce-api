package repository

import (
	"errors"

	"github.com/hermantrym/commerce-api/internal/entity"
	"gorm.io/gorm"
)

// PaymentRepository defines the interface for payment data access.
type PaymentRepository interface {
	Create(payment *entity.Payment) error
	FindByOrderID(orderID string) (*entity.Payment, error)
	Update(payment *entity.Payment) error
}

type paymentRepo struct {
	db *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) PaymentRepository {
	return &paymentRepo{db: db}
}

// Create records a new payment transaction.
func (r *paymentRepo) Create(payment *entity.Payment) error {
	return r.db.Create(payment).Error
}

// FindByOrderID retrieves the payment details for a specific order.
func (r *paymentRepo) FindByOrderID(orderID string) (*entity.Payment, error) {
	var payment entity.Payment
	err := r.db.Where("order_id = ?", orderID).First(&payment).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &payment, nil
}

// Update modifies payment status or gateway response.
func (r *paymentRepo) Update(payment *entity.Payment) error {
	return r.db.Save(payment).Error
}
