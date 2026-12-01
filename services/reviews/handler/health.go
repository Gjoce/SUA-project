package handler

import (
	"context"

	api "library/reviews/ogen"
)

func (h *Handler) Health(context.Context) (*api.Health, error) {
	return &api.Health{Status: "ok"}, nil
}
