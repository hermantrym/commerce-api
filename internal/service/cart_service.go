package service

import (
	"github.com/google/uuid"
	"github.com/hermantrym/commerce-api/internal/entity"
	"github.com/hermantrym/commerce-api/internal/repository"
)

type CartService interface {
	GetMyCart(userID string) ([]entity.CartItem, error)
	AddToCart(userID, productID string, quantity int) error
	RemoveItem(itemID string) error
}

type cartService struct {
	cartRepo repository.CartRepository
}

func NewCartService(cartRepo repository.CartRepository) CartService {
	return &cartService{cartRepo: cartRepo}
}

func (s *cartService) GetMyCart(userID string) ([]entity.CartItem, error) {
	return s.cartRepo.FindByUserID(userID)
}

// AddToCart handles logic: if item exists -> update qty, else -> create new.
func (s *cartService) AddToCart(userID, productID string, quantity int) error {
	// Check if item already exists in cart
	existingItem, err := s.cartRepo.FindItem(userID, productID)
	if err != nil {
		return err
	}

	// If exists, update quantity
	if existingItem != nil {
		existingItem.Quantity += quantity
		return s.cartRepo.UpdateItem(existingItem)
	}

	// If not exists, parse IDs and create new cart item
	uID, err := uuid.Parse(userID)
	if err != nil {
		return err
	}
	pID, err := uuid.Parse(productID)
	if err != nil {
		return err
	}

	newItem := &entity.CartItem{
		UserID:    uID,
		ProductID: pID,
		Quantity:  quantity,
	}

	return s.cartRepo.AddItem(newItem)
}

func (s *cartService) RemoveItem(itemID string) error {
	return s.cartRepo.RemoveItem(itemID)
}
