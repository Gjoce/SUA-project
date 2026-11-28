package handler

import (
	"context"

	api "library/inventory/ogen"
)

func (h *Handler) Health(ctx context.Context) (*api.Health, error) {
	return &api.Health{Status: "ok"}, nil
}
