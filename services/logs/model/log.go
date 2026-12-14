package model

import "time"

type Log struct {
	ID            int64     `gorm:"primaryKey"`
	Timestamp     time.Time `gorm:"not null;index"`
	Level         string    `gorm:"not null"`
	URL           string
	CorrelationID string `gorm:"index"`
	Service       string `gorm:"index"`
	Message       string
	ImportedAt    time.Time `gorm:"not null;index"`
}
