package handler

import (
	"context"
	"errors"
	"net/http"

	api "library/catalog/ogen"
	"library/catalog/service"
)

type Handler struct {
	catalog *service.CatalogService
}

func NewHandler(catalog *service.CatalogService) *Handler {
	return &Handler{catalog: catalog}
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
