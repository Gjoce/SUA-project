package handler

import (
	"context"

	"library/common/httpx"
	api "library/reviews/ogen"
	"library/reviews/service"
)

type Handler struct {
	reviews *service.ReviewService
}

func NewHandler(s *service.ReviewService) *Handler {
	return &Handler{reviews: s}
}

func (h *Handler) NewError(_ context.Context, err error) *api.DefaultStatusCode {
	status, message := httpx.ErrorResponse(err)
	return &api.DefaultStatusCode{StatusCode: status, Response: api.Error{Message: api.NewOptString(message)}}
}
