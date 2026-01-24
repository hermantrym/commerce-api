package entity

import (
	"time"

	"github.com/google/uuid"
)

// Order represents the orders table.
type Order struct {
	ID              uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	UserID          uuid.UUID `gorm:"type:uuid;not null" json:"user_id"`
	Status          string    `gorm:"type:order_status;default:'pending'" json:"status"`
	TotalAmount     float64   `gorm:"type:decimal(15,2);not null" json:"total_amount"`
	ShippingAddress string    `gorm:"type:text" json:"shipping_address"`
	CreatedAt       time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	User      User           `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Items     []OrderItem    `gorm:"foreignKey:OrderID;constraint:OnDelete:CASCADE" json:"items,omitempty"`
	Histories []OrderHistory `gorm:"foreignKey:OrderID;constraint:OnDelete:CASCADE" json:"histories,omitempty"`
	Payment   *Payment       `gorm:"foreignKey:OrderID" json:"payment,omitempty"` // One-to-One (latest payment)
}

// OrderItem represents the order_items table.
type OrderItem struct {
	ID              uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	OrderID         uuid.UUID `gorm:"type:uuid;not null" json:"order_id"`
	ProductID       uuid.UUID `gorm:"type:uuid;not null" json:"product_id"`
	Quantity        int       `gorm:"not null" json:"quantity"`
	PriceAtPurchase float64   `gorm:"type:decimal(15,2);not null" json:"price_at_purchase"`
	CreatedAt       time.Time `gorm:"autoCreateTime" json:"created_at"`

	// Relations
	Product Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
}

// OrderHistory represents the order_histories table.
type OrderHistory struct {
	ID        uuid.UUID  `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	OrderID   uuid.UUID  `gorm:"type:uuid;not null" json:"order_id"`
	Status    string     `gorm:"type:order_status;not null" json:"status"`
	Notes     string     `gorm:"type:text" json:"notes"`
	CreatedBy *uuid.UUID `gorm:"type:uuid" json:"created_by"` // Pointer allows NULL
	CreatedAt time.Time  `gorm:"autoCreateTime" json:"created_at"`

	// Relations
	Creator *User `gorm:"foreignKey:CreatedBy" json:"creator,omitempty"`
}
