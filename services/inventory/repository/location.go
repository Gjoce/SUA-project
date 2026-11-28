package repository

import (
	"gorm.io/gorm"

	"library/inventory/model"
)

type LocationRepository struct {
	db *gorm.DB
}

func NewLocationRepository(db *gorm.DB) *LocationRepository {
	return &LocationRepository{db: db}
}

func (r *LocationRepository) List(tx ...*gorm.DB) ([]model.Location, error) {
	var locations []model.Location

	return locations, conn(r.db, tx).Order("name").Find(&locations).Error
}

func (r *LocationRepository) FindByID(id int64, tx ...*gorm.DB) (*model.Location, error) {
	var location model.Location

	return &location, conn(r.db, tx).First(&location, id).Error
}

func (r *LocationRepository) Save(location *model.Location, tx ...*gorm.DB) error {
	return conn(r.db, tx).Save(location).Error
}

func (r *LocationRepository) Delete(id int64, tx ...*gorm.DB) error {
	res := conn(r.db, tx).Delete(&model.Location{}, id)
	if res.Error == nil && res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return res.Error
}
