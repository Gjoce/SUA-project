package handler

import (
	"context"

	"library/common/httpx"
	api "library/reservations/ogen"
	"library/reservations/service"
)

type Handler struct {
	reservations *service.ReservationService
}

func NewHandler(s *service.ReservationService) *Handler {
	return &Handler{reservations: s}
}

func (h *Handler) NewError(_ context.Context, err error) *api.DefaultStatusCode {
	status, message := httpx.ErrorResponse(err)
	return &api.DefaultStatusCode{StatusCode: status, Response: api.Error{Message: api.NewOptString(message)}}
}
