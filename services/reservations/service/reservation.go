package service

import (
	"context"
	"fmt"

	"library/reservations/auth"
	"library/reservations/client"
	"library/reservations/model"
	"library/reservations/repository"
)

type ReservationService struct {
	repo    *repository.ReservationRepository
	library *client.LibraryClient
}

func NewReservationService(repo *repository.ReservationRepository, library *client.LibraryClient) *ReservationService {
	return &ReservationService{repo: repo, library: library}
}

func (s *ReservationService) Create(ctx context.Context, memberID, bookID int64) (*model.Reservation, error) {
	if err := auth.RequireMember(ctx, memberID); err != nil {
		return nil, err
	}
	copies, err := s.library.AvailableCopies(ctx, bookID)
	if err != nil {
		return nil, err
	}
	if copies > 0 {
		return nil, fmt.Errorf("%w: a copy is available", ErrConflict)
	}
	reservation := &model.Reservation{MemberID: memberID, BookID: bookID, Status: model.Active}
	return reservation, s.repo.Create(ctx, reservation)
}

func (s *ReservationService) List(ctx context.Context, memberID int64) ([]model.Reservation, error) {
	memberID, err := auth.MemberFilter(ctx, memberID)
	if err != nil {
		return nil, err
	}
	return s.repo.List(ctx, memberID)
}

func (s *ReservationService) Get(ctx context.Context, id int64) (*model.Reservation, error) {
	reservation, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := auth.RequireMember(ctx, reservation.MemberID); err != nil {
		return nil, err
	}
	return reservation, nil
}

func (s *ReservationService) Cancel(ctx context.Context, id int64) (*model.Reservation, error) {
	reservation, err := s.Get(ctx, id)
	if err != nil || reservation.Status == model.Cancelled {
		return reservation, err
	}
	if err := s.repo.UpdateActive(ctx, id, map[string]any{"status": model.Cancelled}); err != nil {
		return nil, err
	}
	reservation.Status = model.Cancelled
	return reservation, nil
}

func (s *ReservationService) SetNote(ctx context.Context, id int64, note string) (*model.Reservation, error) {
	return s.update(ctx, id, map[string]any{"note": note})
}

func (s *ReservationService) SetNotification(ctx context.Context, id int64, notify bool) (*model.Reservation, error) {
	return s.update(ctx, id, map[string]any{"notify": notify})
}

func (s *ReservationService) update(ctx context.Context, id int64, fields map[string]any) (*model.Reservation, error) {
	if _, err := s.Get(ctx, id); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateActive(ctx, id, fields); err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}
