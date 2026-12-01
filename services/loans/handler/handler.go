package handler

import (
	"context"
	"errors"
	"net/http"

	"gorm.io/gorm"

	"library/loans/client"
	"library/loans/log"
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
	status := http.StatusInternalServerError
	message := "internal server error"
	switch {
	case errors.Is(err, service.ErrUnauthorized):
		status, message = http.StatusUnauthorized, err.Error()
	case errors.Is(err, service.ErrForbidden):
		status, message = http.StatusForbidden, err.Error()
	case errors.Is(err, service.ErrInvalid):
		status, message = http.StatusBadRequest, err.Error()
	case errors.Is(err, client.ErrNotFound):
		status, message = http.StatusNotFound, err.Error()
	case errors.Is(err, client.ErrConflict), errors.Is(err, service.ErrConflict):
		status, message = http.StatusConflict, err.Error()
	case errors.Is(err, gorm.ErrRecordNotFound):
		status, message = http.StatusNotFound, "resource not found"
	case errors.Is(err, gorm.ErrDuplicatedKey):
		status, message = http.StatusConflict, "resource already exists"
	case errors.Is(err, service.ErrUnavailable), errors.Is(err, client.ErrUnavailable):
		status, message = http.StatusServiceUnavailable, client.ErrUnavailable.Error()
	default:
		log.Logger.Error("internal error", "error", err)
	}
	return &api.DefaultStatusCode{StatusCode: status, Response: api.Error{Message: api.NewOptString(message)}}
}
