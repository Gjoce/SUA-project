package model

import "time"

type Review struct {
	ID        int64 `gorm:"primaryKey"`
	MemberID  int64 `gorm:"not null;uniqueIndex:member_book_review"`
	BookID    int64 `gorm:"not null;index;uniqueIndex:member_book_review"`
	Rating    int   `gorm:"not null;check:rating BETWEEN 1 AND 5"`
	Comment   string
	CreatedAt time.Time
	Reports   []Report `gorm:"constraint:OnDelete:CASCADE"`
}

type Report struct {
	ID       int64  `gorm:"primaryKey"`
	ReviewID int64  `gorm:"not null;uniqueIndex:member_review_report"`
	MemberID int64  `gorm:"not null;uniqueIndex:member_review_report"`
	Reason   string `gorm:"not null"`
}
