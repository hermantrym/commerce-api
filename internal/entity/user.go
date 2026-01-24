package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// User represents the users table in the database.
type User struct {
	ID          uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	FirebaseUID string         `gorm:"type:varchar(128);uniqueIndex;not null" json:"firebase_uid"`
	Email       string         `gorm:"type:varchar(255);uniqueIndex;not null" json:"email"`
	Name        string         `gorm:"type:varchar(100)" json:"name"`
	Phone       string         `gorm:"type:varchar(20)" json:"phone"`
	AvatarURL   string         `gorm:"type:text" json:"avatar_url"`
	Role        string         `gorm:"type:user_role;default:'customer'" json:"role"` // Enum handled as string
	CreatedAt   time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}
