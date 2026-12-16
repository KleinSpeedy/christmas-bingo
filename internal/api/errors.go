package api

import (
	"errors"
	"log"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/kleinspeedy/christmas-bingo/internal/service"
)

func mapServiceError(err error) error {
	var serviceErr *service.ServiceError
	if !errors.As(err, &serviceErr) {
		log.Printf("service request failed: %v", err)
		return huma.NewError(http.StatusInternalServerError, "The request could not be completed")
	}

	status := http.StatusInternalServerError
	switch serviceErr.Code {
	case service.ErrorInvalid:
		status = http.StatusBadRequest
	case service.ErrorUnauthenticated:
		status = http.StatusUnauthorized
	case service.ErrorConflict:
		status = http.StatusConflict
	case service.ErrorNotFound:
		status = http.StatusNotFound
	case service.ErrorForbidden:
		status = http.StatusForbidden
	case service.ErrorInternal:
		log.Printf("internal service error: %v", err)
	default:
		log.Printf("unmapped service error: %v", err)
	}
	return huma.NewError(status, serviceErr.Message)
}
