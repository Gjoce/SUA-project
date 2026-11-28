package handler

import (
	"context"
	"errors"
	"net/http"

	api "library/members/ogen"
	"library/members/service"
)

type Handler struct {
	members *service.MemberService
}

func NewHandler(members *service.MemberService) *Handler {
	return &Handler{members: members}
}

func (h *Handler) NewError(ctx context.Context, err error) *api.DefaultStatusCode {
	status := http.StatusInternalServerError
	message := "internal server error"

	switch {
	case errors.Is(err, service.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, service.ErrConflict):
		status = http.StatusConflict
	case errors.Is(err, service.ErrInvalid):
		status = http.StatusBadRequest
	}

	if status != http.StatusInternalServerError {
		message = err.Error()
	}

	return &api.DefaultStatusCode{
		StatusCode: status,
		Response:   api.Error{Message: api.NewOptString(message)},
	}
}
