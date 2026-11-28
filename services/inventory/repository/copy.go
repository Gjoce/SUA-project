package repository

import (
	"gorm.io/gorm"

	"library/inventory/model"
)

type CopyRepository struct {
	db *gorm.DB
}

func NewCopyRepository(db *gorm.DB) *CopyRepository {
	return &CopyRepository{db: db}
}

func (r *CopyRepository) List(bookID int64, status string, tx ...*gorm.DB) ([]model.Copy, error) {
	db := conn(r.db, tx).Preload("Location").Order("id")
	if bookID != 0 {
		db = db.Where("book_id = ?", bookID)
	}
	if status != "" {
		db = db.Where("status = ?", status)
	}
	var copies []model.Copy

	return copies, db.Find(&copies).Error
}

func (r *CopyRepository) FindByID(id int64, tx ...*gorm.DB) (*model.Copy, error) {
	var c model.Copy

	return &c, conn(r.db, tx).Preload("Location").First(&c, id).Error
}

func (r *CopyRepository) Save(c *model.Copy, tx ...*gorm.DB) error {
	return conn(r.db, tx).Omit("Location").Save(c).Error
}

func (r *CopyRepository) UpdateStatus(id int64, status, expected string, tx ...*gorm.DB) (int64, error) {
	db := conn(r.db, tx).Model(&model.Copy{}).Where("id = ?", id)
	if expected != "" {
		db = db.Where("status = ?", expected)
	}
	res := db.Update("status", status)

	return res.RowsAffected, res.Error
}

func (r *CopyRepository) Availability(bookID int64, tx ...*gorm.DB) (int64, []int64, error) {
	db := conn(r.db, tx)
	var total int64
	if err := db.Model(&model.Copy{}).Where("book_id = ?", bookID).Count(&total).Error; err != nil {
		return 0, nil, err
	}
	availableIDs := []int64{}
	err := db.Model(&model.Copy{}).
		Where("book_id = ? AND status = ?", bookID, model.StatusAvailable).
		Order("id").Pluck("id", &availableIDs).Error

	return total, availableIDs, err
}

func (r *CopyRepository) Delete(id int64, tx ...*gorm.DB) error {
	return conn(r.db, tx).Delete(&model.Copy{}, id).Error
}

func (r *CopyRepository) CountByLocation(locationID int64, tx ...*gorm.DB) (int64, error) {
	var n int64

	return n, conn(r.db, tx).Model(&model.Copy{}).Where("location_id = ?", locationID).Count(&n).Error
}

func conn(db *gorm.DB, tx []*gorm.DB) *gorm.DB {
	if len(tx) > 0 && tx[0] != nil {
		return tx[0]
	}

	return db
}
