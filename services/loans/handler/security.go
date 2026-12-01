package handler

import (
	"context"
	"crypto/subtle"

	api "library/loans/ogen"
	"library/loans/service"
)

type Security struct{ token string }

func NewSecurity(token string) *Security { return &Security{token: token} }

func (s *Security) HandleServiceToken(ctx context.Context, _ api.OperationName, token api.ServiceToken) (context.Context, error) {
	if s.token == "" || subtle.ConstantTimeCompare([]byte(s.token), []byte(token.APIKey)) != 1 {
		return ctx, service.ErrUnauthorized
	}
	return ctx, nil
}

func (h *Handler) CheckEligibility(ctx context.Context, params api.CheckEligibilityParams) (*api.Eligibility, error) {
	eligible, err := h.loans.Eligible(ctx, params.MemberId, params.BookId)
	if err != nil {
		return nil, err
	}
	return &api.Eligibility{Eligible: eligible}, nil
}
