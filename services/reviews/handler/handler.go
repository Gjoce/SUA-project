package handler

import (
	"context"
	"errors"
	"net/http"

	"gorm.io/gorm"

	"library/reviews/client"
	"library/reviews/log"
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
	status := http.StatusInternalServerError
	message := "internal server error"
	switch {
	case errors.Is(err, service.ErrForbidden):
		status, message = http.StatusForbidden, err.Error()
	case errors.Is(err, service.ErrInvalid):
		status, message = http.StatusBadRequest, err.Error()
	case errors.Is(err, service.ErrNotFound):
		status, message = http.StatusNotFound, err.Error()
	case errors.Is(err, service.ErrConflict):
		status, message = http.StatusConflict, err.Error()
	case errors.Is(err, gorm.ErrRecordNotFound):
		status, message = http.StatusNotFound, "resource not found"
	case errors.Is(err, gorm.ErrDuplicatedKey):
		status, message = http.StatusConflict, "resource already exists"
	case errors.Is(err, client.ErrUnavailable):
		status, message = http.StatusServiceUnavailable, client.ErrUnavailable.Error()
	default:
		log.Logger.Error("internal error", "error", err)
	}
	return &api.DefaultStatusCode{StatusCode: status, Response: api.Error{Message: api.NewOptString(message)}}
}
