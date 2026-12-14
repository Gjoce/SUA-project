package handler

import (
	"context"
	"fmt"

	"library/members/auth"
	api "library/members/ogen"
	"library/members/service"
)

func (h *Handler) HandleBearerAuth(ctx context.Context, _ api.OperationName, t api.BearerAuth) (context.Context, error) {
	claims, err := auth.Parse(h.jwtSecret, t.Token)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", service.ErrUnauthorized, err)
	}

	return auth.WithClaims(ctx, claims), nil
}

func requireLibrarian(ctx context.Context) error {
	if auth.FromContext(ctx).Role != auth.RoleLibrarian {
		return fmt.Errorf("%w: librarian role required", service.ErrForbidden)
	}

	return nil
}

func requireSelfOrLibrarian(ctx context.Context, memberID int64) error {
	claims := auth.FromContext(ctx)
	if claims.Role == auth.RoleLibrarian || claims.MemberID == memberID {
		return nil
	}

	return fmt.Errorf("%w: not your account", service.ErrForbidden)
}
