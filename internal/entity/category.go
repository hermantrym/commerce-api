package entity

import (
	"time"

	"github.com/google/uuid"
)

// Category represents the categories table.
type Category struct {
	ID        uuid.UUID  `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	ParentID  *uuid.UUID `gorm:"type:uuid" json:"parent_id"` // Pointer allows NULL
	Name      string     `gorm:"type:varchar(100);not null" json:"name"`
	Slug      string     `gorm:"type:varchar(150);uniqueIndex;not null" json:"slug"`
	IconURL   string     `gorm:"type:text" json:"icon_url"`
	CreatedAt time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time  `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	Parent   *Category  `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
	Children []Category `gorm:"foreignKey:ParentID" json:"children,omitempty"`
	Products []Product  `gorm:"many2many:product_categories;" json:"products,omitempty"`
}
