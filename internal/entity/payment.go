package entity

import (
	"time"

	"github.com/google/uuid"
)

// Payment represents the payments table.
type Payment struct {
	ID               uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	OrderID          uuid.UUID `gorm:"type:uuid;not null" json:"order_id"`
	Amount           float64   `gorm:"type:decimal(15,2);not null" json:"amount"`
	Provider         string    `gorm:"type:payment_provider;not null" json:"provider"`
	Status           string    `gorm:"type:payment_status;default:'pending'" json:"status"`
	PaymentGatewayID string    `gorm:"type:varchar(255)" json:"payment_gateway_id"`

	// Serializer JSON allows mapping PostgreSQL JSONB to Go Map automatically
	GatewayResponse map[string]interface{} `gorm:"type:jsonb;serializer:json" json:"gateway_response"`

	PaidAt    *time.Time `json:"paid_at"` // Pointer allows NULL
	CreatedAt time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
}
