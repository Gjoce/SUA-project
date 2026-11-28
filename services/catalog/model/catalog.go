package model

import "time"

type Genre struct {
	ID        int64  `gorm:"primaryKey"`
	Name      string `gorm:"not null;uniqueIndex"`
	CreatedAt time.Time
}

type Book struct {
	ID            int64  `gorm:"primaryKey"`
	Title         string `gorm:"not null;index"`
	Author        string `gorm:"not null;index"`
	Isbn          string
	PublishedYear *int
	GenreID       *int64 `gorm:"index"`
	Genre         *Genre
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
