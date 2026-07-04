package handler

import (
	"errors"
	"net/http"

	"taskmanager/internal/service"
	"taskmanager/pkg/httpresponse"
)

// writeServiceError сопоставляет ошибки сервисного слоя с HTTP-статусами.
func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrValidation):
		httpresponse.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, service.ErrUnauthorized):
		httpresponse.Error(w, http.StatusUnauthorized, err.Error())
	case errors.Is(err, service.ErrForbidden):
		httpresponse.Error(w, http.StatusForbidden, err.Error())
	case errors.Is(err, service.ErrNotFound):
		httpresponse.Error(w, http.StatusNotFound, err.Error())
	case errors.Is(err, service.ErrConflict):
		httpresponse.Error(w, http.StatusConflict, err.Error())
	default:
		httpresponse.Error(w, http.StatusInternalServerError, "внутренняя ошибка сервера")
	}
}
