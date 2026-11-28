package model

import "time"

const (
	Active   = "active"
	Returned = "returned"
)

type Loan struct {
	ID        int64  `gorm:"primaryKey"`
	MemberID  int64  `gorm:"not null;index:loan_member_book"`
	BookID    int64  `gorm:"not null;index:loan_member_book"`
	CopyID    int64  `gorm:"not null;uniqueIndex:active_copy,where:status = 'active'"`
	Status    string `gorm:"not null"`
	DueAt     time.Time
	CreatedAt time.Time
	Note      string
}
