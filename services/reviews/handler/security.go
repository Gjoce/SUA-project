package handler

import (
	"context"

	"library/reviews/auth"
	api "library/reviews/ogen"
)

func (h *Handler) HandleBearerAuth(ctx context.Context, _ api.OperationName, token api.BearerAuth) (context.Context, error) {
	claims, err := auth.Parse(h.jwtSecret, token.Token)
	if err != nil {
		return nil, err
	}
	return auth.WithClaims(ctx, claims), nil
}
