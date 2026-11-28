package repository

import (
	"gorm.io/gorm"

	"library/catalog/model"
)

type GenreRepository struct {
	db *gorm.DB
}

func NewGenreRepository(db *gorm.DB) *GenreRepository {
	return &GenreRepository{db: db}
}

func (r *GenreRepository) List(tx ...*gorm.DB) ([]model.Genre, error) {
	var genres []model.Genre

	return genres, conn(r.db, tx).Order("name").Find(&genres).Error
}

func (r *GenreRepository) FindByID(id int64, tx ...*gorm.DB) (*model.Genre, error) {
	var genre model.Genre

	return &genre, conn(r.db, tx).First(&genre, id).Error
}

func (r *GenreRepository) Save(genre *model.Genre, tx ...*gorm.DB) error {
	return conn(r.db, tx).Save(genre).Error
}

func (r *GenreRepository) Delete(id int64, tx ...*gorm.DB) error {
	res := conn(r.db, tx).Delete(&model.Genre{}, id)
	if res.Error == nil && res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return res.Error
}
