package auth

import "time"

type RefreshToken struct {
	ID uint `gorm:"primaryKey"`

	UserID uint `gorm:"not null;index"`

	JTI string `gorm:"size:600;not null;uniqueIndex"`

	DeviceName string `gorm:"size:255"`

	ExpiresAt time.Time `gorm:"not null"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
