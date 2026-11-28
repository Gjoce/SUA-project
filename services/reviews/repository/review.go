package repository

import (
	"context"

	"gorm.io/gorm"

	"library/reviews/model"
)

type ReviewRepository struct{ db *gorm.DB }

func NewReviewRepository(db *gorm.DB) *ReviewRepository { return &ReviewRepository{db: db} }

func (r *ReviewRepository) Create(ctx context.Context, review *model.Review) error {
	return r.db.WithContext(ctx).Create(review).Error
}

func (r *ReviewRepository) Get(ctx context.Context, id int64) (*model.Review, error) {
	var review model.Review
	err := r.db.WithContext(ctx).First(&review, id).Error
	return &review, err
}

func (r *ReviewRepository) List(ctx context.Context, bookID int64) ([]model.Review, error) {
	var reviews []model.Review
	err := r.db.WithContext(ctx).Where("book_id = ?", bookID).Order("id DESC").Find(&reviews).Error
	return reviews, err
}

func (r *ReviewRepository) Update(ctx context.Context, review *model.Review) error {
	return changed(r.db.WithContext(ctx).Model(review).Updates(map[string]any{
		"rating": review.Rating, "comment": review.Comment,
	}))
}

func (r *ReviewRepository) Delete(ctx context.Context, id int64) error {
	return changed(r.db.WithContext(ctx).Delete(&model.Review{}, id))
}

func (r *ReviewRepository) CreateReport(ctx context.Context, report *model.Report) error {
	return r.db.WithContext(ctx).Create(report).Error
}

func (r *ReviewRepository) GetReport(ctx context.Context, reviewID, reportID int64) (*model.Report, error) {
	var report model.Report
	err := r.db.WithContext(ctx).Where("review_id = ?", reviewID).First(&report, reportID).Error
	return &report, err
}

func (r *ReviewRepository) UpdateReport(ctx context.Context, report *model.Report) error {
	return changed(r.db.WithContext(ctx).Model(report).Update("reason", report.Reason))
}

func (r *ReviewRepository) DeleteReport(ctx context.Context, reportID int64) error {
	return changed(r.db.WithContext(ctx).Delete(&model.Report{}, reportID))
}

func changed(result *gorm.DB) error {
	if result.Error == nil && result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return result.Error
}
