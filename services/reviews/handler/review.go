package handler

import (
	"context"

	"library/reviews/model"
	api "library/reviews/ogen"
)

func (h *Handler) ListBookReviews(ctx context.Context, params api.ListBookReviewsParams) ([]api.Review, error) {
	rows, err := h.reviews.List(ctx, params.BookId)
	if err != nil {
		return nil, err
	}
	out := make([]api.Review, len(rows))
	for i := range rows {
		out[i] = *reviewToAPI(&rows[i])
	}
	return out, nil
}

func (h *Handler) CreateReview(ctx context.Context, req *api.ReviewInput) (*api.Review, error) {
	row, err := h.reviews.Create(ctx, req.MemberId, req.BookId, req.Rating, req.Comment)
	if err != nil {
		return nil, err
	}
	return reviewToAPI(row), nil
}

func (h *Handler) GetReview(ctx context.Context, params api.GetReviewParams) (*api.Review, error) {
	row, err := h.reviews.Get(ctx, params.ReviewId)
	if err != nil {
		return nil, err
	}
	return reviewToAPI(row), nil
}

func (h *Handler) UpdateReview(ctx context.Context, req *api.ReviewUpdate, params api.UpdateReviewParams) (*api.Review, error) {
	row, err := h.reviews.Update(ctx, params.ReviewId, req.Rating, req.Comment)
	if err != nil {
		return nil, err
	}
	return reviewToAPI(row), nil
}

func (h *Handler) DeleteReview(ctx context.Context, params api.DeleteReviewParams) error {
	return h.reviews.Delete(ctx, params.ReviewId)
}

func (h *Handler) CreateReport(ctx context.Context, req *api.ReportInput, params api.CreateReportParams) (*api.Report, error) {
	row, err := h.reviews.CreateReport(ctx, params.ReviewId, req.MemberId, req.Reason)
	if err != nil {
		return nil, err
	}
	return reportToAPI(row), nil
}

func (h *Handler) UpdateReport(ctx context.Context, req *api.ReportInput, params api.UpdateReportParams) (*api.Report, error) {
	row, err := h.reviews.UpdateReport(ctx, params.ReviewId, params.ReportId, req.MemberId, req.Reason)
	if err != nil {
		return nil, err
	}
	return reportToAPI(row), nil
}

func (h *Handler) DeleteReport(ctx context.Context, params api.DeleteReportParams) error {
	return h.reviews.DeleteReport(ctx, params.ReviewId, params.ReportId)
}

func reviewToAPI(row *model.Review) *api.Review {
	return &api.Review{
		ID: row.ID, MemberId: row.MemberID, BookId: row.BookID,
		Rating: row.Rating, Comment: row.Comment, CreatedAt: row.CreatedAt,
	}
}

func reportToAPI(row *model.Report) *api.Report {
	return &api.Report{ID: row.ID, ReviewId: row.ReviewID, MemberId: row.MemberID, Reason: row.Reason}
}
