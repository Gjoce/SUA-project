package handler

import (
	"context"

	"library/loans/auth"
	api "library/loans/ogen"
)

func (h *Handler) HandleBearerAuth(ctx context.Context, _ api.OperationName, token api.BearerAuth) (context.Context, error) {
	claims, err := auth.Parse(h.jwtSecret, token.Token)
	if err != nil {
		return nil, err
	}
	return auth.WithClaims(ctx, claims), nil
}

func (h *Handler) CheckEligibility(ctx context.Context, params api.CheckEligibilityParams) (*api.Eligibility, error) {
	if err := auth.RequireMember(ctx, params.MemberId); err != nil {
		return nil, err
	}
	eligible, err := h.loans.Eligible(ctx, params.MemberId, params.BookId)
	if err != nil {
		return nil, err
	}
	return &api.Eligibility{Eligible: eligible}, nil
}
