package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/ogen-go/ogen/ogenerrors"
	"gorm.io/gorm"

	"library/loans/auth"
	"library/loans/client"
	"library/loans/log"
	api "library/loans/ogen"
	"library/loans/service"
)

type Handler struct {
	loans     *service.LoanService
	jwtSecret []byte
}

func NewHandler(s *service.LoanService, jwtSecret []byte) *Handler {
	return &Handler{loans: s, jwtSecret: jwtSecret}
}

func (h *Handler) NewError(ctx context.Context, err error) *api.DefaultStatusCode {
	status := http.StatusInternalServerError
	message := "internal server error"
	var code api.OptString
	var securityErr *ogenerrors.SecurityError
	switch {
	case errors.Is(err, auth.ErrExpired):
		status, message = http.StatusUnauthorized, "token expired"
		code.SetTo("token_expired")
	case errors.Is(err, auth.ErrInvalidToken), errors.As(err, &securityErr):
		status, message = http.StatusUnauthorized, auth.ErrInvalidToken.Error()
		code.SetTo("invalid_token")
	case errors.Is(err, auth.ErrForbidden):
		status, message = http.StatusForbidden, auth.ErrForbidden.Error()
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
	}
	if status >= 500 {
		log.Logger.ErrorContext(ctx, err.Error())
	} else {
		log.Logger.WarnContext(ctx, err.Error())
	}
	return &api.DefaultStatusCode{
		StatusCode: status,
		Response:   api.Error{Code: code, Message: api.NewOptString(message)},
	}
}
