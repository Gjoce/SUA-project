package repository

import (
	"time"

	"gorm.io/gorm"

	"library/logs/model"
)

type LogRepository struct {
	db *gorm.DB
}

func NewLogRepository(db *gorm.DB) *LogRepository {
	return &LogRepository{db: db}
}

func (r *LogRepository) CreateAll(logs []model.Log, tx ...*gorm.DB) error {
	return conn(r.db, tx).CreateInBatches(logs, 200).Error
}

func (r *LogRepository) ListBetween(from, to time.Time, tx ...*gorm.DB) ([]model.Log, error) {
	logs := []model.Log{}

	return logs, conn(r.db, tx).Where("timestamp >= ? AND timestamp < ?", from, to).Order("timestamp, id").Find(&logs).Error
}

func (r *LogRepository) DeleteAll(tx ...*gorm.DB) error {
	return conn(r.db, tx).Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&model.Log{}).Error
}

func conn(db *gorm.DB, tx []*gorm.DB) *gorm.DB {
	if len(tx) > 0 && tx[0] != nil {
		return tx[0]
	}

	return db
}
