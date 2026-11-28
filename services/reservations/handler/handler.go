package handler

import (
	"context"
	"errors"
	"net/http"

	"gorm.io/gorm"

	"library/reservations/client"
	"library/reservations/log"
	api "library/reservations/ogen"
	"library/reservations/repository"
	"library/reservations/service"
)

type Handler struct {
	reservations *service.ReservationService
}

func NewHandler(s *service.ReservationService) *Handler {
	return &Handler{reservations: s}
}

func (h *Handler) NewError(_ context.Context, err error) *api.DefaultStatusCode {
	status := http.StatusInternalServerError
	message := "internal server error"
	switch {
	case errors.Is(err, client.ErrNotFound):
		status, message = http.StatusNotFound, err.Error()
	case errors.Is(err, service.ErrConflict), errors.Is(err, repository.ErrInactive):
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
