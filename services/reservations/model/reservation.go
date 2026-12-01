package model

import "time"

const (
	Active    = "active"
	Cancelled = "cancelled"
)

type Reservation struct {
	ID        int64  `gorm:"primaryKey"`
	MemberID  int64  `gorm:"not null;uniqueIndex:active_reservation,where:status = 'active'"`
	BookID    int64  `gorm:"not null;uniqueIndex:active_reservation,where:status = 'active'"`
	Status    string `gorm:"not null"`
	Note      string
	Notify    bool
	CreatedAt time.Time
}
