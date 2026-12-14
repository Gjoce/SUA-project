package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/ogen-go/ogen/ogenerrors"

	"library/logs/log"
	api "library/logs/ogen"
	"library/logs/service"
)

type Handler struct {
	logs      *service.LogService
	jwtSecret []byte
}

func NewHandler(logs *service.LogService, jwtSecret []byte) *Handler {
	return &Handler{logs: logs, jwtSecret: jwtSecret}
}

func (h *Handler) NewError(ctx context.Context, err error) *api.DefaultStatusCode {
	status := http.StatusInternalServerError
	message := "internal server error"

	var securityErr *ogenerrors.SecurityError

	switch {
	case errors.Is(err, service.ErrUnauthorized), errors.As(err, &securityErr):
		status = http.StatusUnauthorized
	case errors.Is(err, service.ErrForbidden):
		status = http.StatusForbidden
	case errors.Is(err, service.ErrInvalid):
		status = http.StatusBadRequest
	case errors.Is(err, service.ErrUnavailable):
		status = http.StatusServiceUnavailable
	}

	if status == http.StatusInternalServerError {
		log.Logger.ErrorContext(ctx, err.Error())
	} else {
		log.Logger.WarnContext(ctx, err.Error())
		message = err.Error()
	}

	return &api.DefaultStatusCode{
		StatusCode: status,
		Response:   api.Error{Message: api.NewOptString(message)},
	}
}
