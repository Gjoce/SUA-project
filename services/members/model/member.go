package model

import "time"

const (
	RoleMember    = "MEMBER"
	RoleLibrarian = "LIBRARIAN"

	StatusActive    = "active"
	StatusSuspended = "suspended"
)

type Member struct {
	ID           int64  `gorm:"primaryKey"`
	Name         string `gorm:"not null"`
	Email        string `gorm:"not null;uniqueIndex"`
	PasswordHash string `gorm:"not null"`
	Role         string `gorm:"not null;default:MEMBER"`
	Status       string `gorm:"not null;default:active;index"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
