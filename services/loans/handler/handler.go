package handler

import (
	"context"

	"library/common/httpx"
	api "library/loans/ogen"
	"library/loans/service"
)

type Handler struct {
	loans *service.LoanService
}

func NewHandler(s *service.LoanService) *Handler {
	return &Handler{loans: s}
}

func (h *Handler) NewError(_ context.Context, err error) *api.DefaultStatusCode {
	status, message := httpx.ErrorResponse(err)
	return &api.DefaultStatusCode{StatusCode: status, Response: api.Error{Message: api.NewOptString(message)}}
}
