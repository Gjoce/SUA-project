package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"library/common/httpx"
	"library/reviews/client"
	"library/reviews/model"
	"library/reviews/repository"
)

type ReviewService struct {
	repo  *repository.ReviewRepository
	loans *client.LoansClient
}

func NewReviewService(repo *repository.ReviewRepository, loans *client.LoansClient) *ReviewService {
	return &ReviewService{repo: repo, loans: loans}
}

func (s *ReviewService) Create(ctx context.Context, memberID, bookID int64, rating int, comment string) (*model.Review, error) {
	eligible, err := s.loans.Eligible(ctx, memberID, bookID)
	if err != nil {
		return nil, err
	}
	if !eligible {
		return nil, fmt.Errorf("%w: a returned loan is required", httpx.ErrConflict)
	}
	review := &model.Review{MemberID: memberID, BookID: bookID, Rating: rating, Comment: strings.TrimSpace(comment)}
	return review, s.repo.Create(ctx, review)
}

func (s *ReviewService) Get(ctx context.Context, id int64) (*model.Review, error) {
	return s.repo.Get(ctx, id)
}

func (s *ReviewService) List(ctx context.Context, bookID int64) ([]model.Review, error) {
	return s.repo.List(ctx, bookID)
}

func (s *ReviewService) Update(ctx context.Context, id int64, rating int, comment string) (*model.Review, error) {
	review, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	review.Rating, review.Comment = rating, strings.TrimSpace(comment)
	return review, s.repo.Update(ctx, review)
}

func (s *ReviewService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

func (s *ReviewService) CreateReport(ctx context.Context, reviewID, memberID int64, reason string) (*model.Report, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return nil, fmt.Errorf("%w: reason cannot be blank", httpx.ErrInvalid)
	}
	review, err := s.repo.Get(ctx, reviewID)
	if err != nil {
		return nil, err
	}
	if memberID == review.MemberID {
		return nil, fmt.Errorf("%w: authors cannot report their own review", httpx.ErrForbidden)
	}
	report := &model.Report{ReviewID: reviewID, MemberID: memberID, Reason: reason}
	if err := s.repo.CreateReport(ctx, report); err != nil {
		if errors.Is(err, gorm.ErrForeignKeyViolated) {
			return nil, httpx.ErrNotFound
		}
		return nil, err
	}
	return report, nil
}

func (s *ReviewService) UpdateReport(ctx context.Context, reviewID, reportID, memberID int64, reason string) (*model.Report, error) {
	report, err := s.repo.GetReport(ctx, reviewID, reportID)
	if err != nil {
		return nil, err
	}
	if memberID != report.MemberID {
		return nil, fmt.Errorf("%w: report belongs to another member", httpx.ErrForbidden)
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return nil, fmt.Errorf("%w: reason cannot be blank", httpx.ErrInvalid)
	}
	report.Reason = reason
	return report, s.repo.UpdateReport(ctx, report)
}

func (s *ReviewService) DeleteReport(ctx context.Context, reviewID, reportID int64) error {
	_, err := s.repo.GetReport(ctx, reviewID, reportID)
	if err != nil {
		return err
	}
	return s.repo.DeleteReport(ctx, reportID)
}
