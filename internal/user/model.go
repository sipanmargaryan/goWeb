package user

import "time"

type User struct {
	ID uint `gorm:"primaryKey"`

	CreatedAt time.Time
	UpdatedAt time.Time
	Name      string
	Email     string `gorm:"unique"`
	Password  string
}
