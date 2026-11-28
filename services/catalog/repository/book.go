package repository

import (
	"gorm.io/gorm"

	"library/catalog/model"
)

type BookRepository struct {
	db *gorm.DB
}

func NewBookRepository(db *gorm.DB) *BookRepository {
	return &BookRepository{db: db}
}

func (r *BookRepository) List(query string, genreID int64, tx ...*gorm.DB) ([]model.Book, error) {
	db := conn(r.db, tx).Preload("Genre").Order("title")
	if query != "" {
		like := "%" + query + "%"
		db = db.Where("title LIKE ? OR author LIKE ? OR isbn LIKE ?", like, like, like)
	}
	if genreID != 0 {
		db = db.Where("genre_id = ?", genreID)
	}
	var books []model.Book

	return books, db.Find(&books).Error
}

func (r *BookRepository) FindByID(id int64, tx ...*gorm.DB) (*model.Book, error) {
	var book model.Book

	return &book, conn(r.db, tx).Preload("Genre").First(&book, id).Error
}

func (r *BookRepository) Save(book *model.Book, tx ...*gorm.DB) error {
	return conn(r.db, tx).Omit("Genre").Save(book).Error
}

func (r *BookRepository) Delete(id int64, tx ...*gorm.DB) error {
	res := conn(r.db, tx).Delete(&model.Book{}, id)
	if res.Error == nil && res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return res.Error
}

func (r *BookRepository) CountByGenre(genreID int64, tx ...*gorm.DB) (int64, error) {
	var n int64

	return n, conn(r.db, tx).Model(&model.Book{}).Where("genre_id = ?", genreID).Count(&n).Error
}

func conn(db *gorm.DB, tx []*gorm.DB) *gorm.DB {
	if len(tx) > 0 && tx[0] != nil {
		return tx[0]
	}

	return db
}
