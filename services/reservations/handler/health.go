package handler

import (
	"context"

	api "library/reservations/ogen"
)

func (h *Handler) Health(context.Context) (*api.Health, error) {
	return &api.Health{Status: "ok"}, nil
}
