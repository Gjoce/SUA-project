package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/ogen-go/ogen/ogenerrors"

	"library/inventory/log"
	api "library/inventory/ogen"
	"library/inventory/service"
)

type Handler struct {
	inventory *service.InventoryService
	jwtSecret []byte
}

func NewHandler(inventory *service.InventoryService, jwtSecret []byte) *Handler {
	return &Handler{inventory: inventory, jwtSecret: jwtSecret}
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
	case errors.Is(err, service.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, service.ErrConflict):
		status = http.StatusConflict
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
