package handler

import (
	"context"
	"errors"
	"net/http"

	api "library/inventory/ogen"
	"library/inventory/service"
)

type Handler struct {
	inventory *service.InventoryService
}

func NewHandler(inventory *service.InventoryService) *Handler {
	return &Handler{inventory: inventory}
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
	case errors.Is(err, service.ErrUnavailable):
		status = http.StatusServiceUnavailable
	}

	if status != http.StatusInternalServerError {
		message = err.Error()
	}

	return &api.DefaultStatusCode{
		StatusCode: status,
		Response:   api.Error{Message: api.NewOptString(message)},
	}
}
