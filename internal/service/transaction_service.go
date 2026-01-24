package service

import (
	"errors"

	"github.com/google/uuid"
	"github.com/hermantrym/commerce-api/internal/entity"
	"github.com/hermantrym/commerce-api/internal/repository"
)

type TransactionService interface {
	Checkout(userID string, shippingAddress string) (*entity.Order, error)
	GetMyOrders(userID string) ([]entity.Order, error)
}

type transactionService struct {
	orderRepo repository.OrderRepository
	cartRepo  repository.CartRepository
}

func NewTransactionService(orderRepo repository.OrderRepository, cartRepo repository.CartRepository) TransactionService {
	return &transactionService{
		orderRepo: orderRepo,
		cartRepo:  cartRepo,
	}
}

// Checkout performs the complete transaction process.
func (s *transactionService) Checkout(userID string, shippingAddress string) (*entity.Order, error) {
	// Get User's Cart
	cartItems, err := s.cartRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	if len(cartItems) == 0 {
		return nil, errors.New("cart is empty")
	}

	// Calculate Total & Prepare Order Items
	var totalAmount float64
	var orderItems []entity.OrderItem

	for _, item := range cartItems {
		price := item.Product.Price
		subTotal := price * float64(item.Quantity)
		totalAmount += subTotal

		// Create Order Item (Snapshot of the product at this moment)
		orderItems = append(orderItems, entity.OrderItem{
			ProductID:       item.ProductID,
			Product:         item.Product,
			Quantity:        item.Quantity,
			PriceAtPurchase: price, // Lock the price
		})
	}

	// Create Order Object
	userUUID, _ := uuid.Parse(userID)
	newOrder := &entity.Order{
		UserID:          userUUID,
		Status:          "pending",
		TotalAmount:     totalAmount,
		ShippingAddress: shippingAddress,
		Items:           orderItems,
	}

	// Save Order to Database
	// In a real scenario, this should be wrapped in a Database Transaction (Begin -> Commit)
	if err := s.orderRepo.Create(newOrder); err != nil {
		return nil, err
	}

	// Create Initial History Log
	initialHistory := &entity.OrderHistory{
		OrderID:   newOrder.ID,
		Status:    "pending",
		Notes:     "Order created, waiting for payment",
		CreatedBy: &userUUID,
	}
	_ = s.orderRepo.AddHistory(initialHistory) // Ignore error for log

	// Clear User's Cart
	if err := s.cartRepo.ClearCart(userID); err != nil {
		// Log error but don't fail the order response, as order is already created
	}

	return newOrder, nil
}

func (s *transactionService) GetMyOrders(userID string) ([]entity.Order, error) {
	return s.orderRepo.FindByUserID(userID)
}
