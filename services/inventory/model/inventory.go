package model

import "time"

const (
	StatusAvailable   = "available"
	StatusOnLoan      = "on_loan"
	StatusMaintenance = "maintenance"
	StatusLost        = "lost"
)

type Location struct {
	ID          int64  `gorm:"primaryKey"`
	Name        string `gorm:"not null;uniqueIndex"`
	Description string
	CreatedAt   time.Time
}

type Copy struct {
	ID         int64   `gorm:"primaryKey"`
	BookID     int64   `gorm:"not null;index:idx_copies_book_status"`
	Barcode    *string `gorm:"uniqueIndex"`
	LocationID *int64  `gorm:"index"`
	Location   *Location
	Status     string `gorm:"not null;default:available;index:idx_copies_book_status"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
