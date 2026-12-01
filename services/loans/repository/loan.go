package repository

import (
	"context"

	"gorm.io/gorm"

	"library/loans/model"
)

type LoanRepository struct{ db *gorm.DB }

func NewLoanRepository(db *gorm.DB) *LoanRepository { return &LoanRepository{db: db} }

func (r *LoanRepository) Create(ctx context.Context, loan *model.Loan) error {
	return r.db.WithContext(ctx).Create(loan).Error
}

func (r *LoanRepository) Get(ctx context.Context, id int64) (*model.Loan, error) {
	var loan model.Loan
	err := r.db.WithContext(ctx).First(&loan, id).Error
	return &loan, err
}

func (r *LoanRepository) List(ctx context.Context, memberID, bookID int64, status string) ([]model.Loan, error) {
	db := r.db.WithContext(ctx).Order("id DESC")
	if memberID != 0 {
		db = db.Where("member_id = ?", memberID)
	}
	if bookID != 0 {
		db = db.Where("book_id = ?", bookID)
	}
	if status != "" {
		db = db.Where("status = ?", status)
	}
	var loans []model.Loan
	err := db.Find(&loans).Error
	return loans, err
}

func (r *LoanRepository) HasReturned(ctx context.Context, memberID, bookID int64) (bool, error) {
	var exists bool
	query := r.db.WithContext(ctx).Model(&model.Loan{}).Select("1").
		Where("member_id = ? AND book_id = ? AND status = ?", memberID, bookID, model.Returned)
	err := r.db.WithContext(ctx).Raw("SELECT EXISTS (?)", query).Scan(&exists).Error
	return exists, err
}

func (r *LoanRepository) Update(ctx context.Context, id int64, expected string, fields map[string]any) error {
	query := r.db.WithContext(ctx).Model(&model.Loan{}).Where("id = ?", id)
	if expected != "" {
		query = query.Where("status = ?", expected)
	}
	result := query.Updates(fields)
	if result.Error == nil && result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return result.Error
}

func (r *LoanRepository) DeleteReturned(ctx context.Context, id int64) error {
	result := r.db.WithContext(ctx).Where("status = ?", model.Returned).Delete(&model.Loan{}, id)
	if result.Error == nil && result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return result.Error
}
