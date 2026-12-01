package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"library/reservations/model"
)

var ErrInactive = errors.New("reservation is no longer active")

type ReservationRepository struct{ db *gorm.DB }

func NewReservationRepository(db *gorm.DB) *ReservationRepository {
	return &ReservationRepository{db: db}
}

func (r *ReservationRepository) Create(ctx context.Context, reservation *model.Reservation) error {
	return r.db.WithContext(ctx).Create(reservation).Error
}

func (r *ReservationRepository) Get(ctx context.Context, id int64) (*model.Reservation, error) {
	var reservation model.Reservation
	err := r.db.WithContext(ctx).First(&reservation, id).Error
	return &reservation, err
}

func (r *ReservationRepository) List(ctx context.Context, memberID int64) ([]model.Reservation, error) {
	db := r.db.WithContext(ctx).Order("id DESC")
	if memberID != 0 {
		db = db.Where("member_id = ?", memberID)
	}
	var reservations []model.Reservation
	err := db.Find(&reservations).Error
	return reservations, err
}

func (r *ReservationRepository) UpdateActive(ctx context.Context, id int64, fields map[string]any) error {
	res := r.db.WithContext(ctx).Model(&model.Reservation{}).
		Where("id = ? AND status = ?", id, model.Active).Updates(fields)
	if res.Error == nil && res.RowsAffected == 0 {
		return ErrInactive
	}
	return res.Error
}
