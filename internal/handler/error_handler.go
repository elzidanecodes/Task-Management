package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/elzidanecodes/Task-Management/internal/response"
	"github.com/elzidanecodes/Task-Management/internal/service"
)

func HandleError(w http.ResponseWriter, err error) {

	if errors.Is(err, context.DeadlineExceeded) {
		response.WriteJSON(w, http.StatusGatewayTimeout, response.APIResponse{
			Status:  "error",
			Message: "request timeout",
		})
		return
	}

	if errors.Is(err, service.ErrUserNotFound) ||
		errors.Is(err, service.ErrProjectNotFound) ||
		errors.Is(err, service.ErrTaskNotFound) {

		response.WriteJSON(w, http.StatusNotFound, response.APIResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	if errors.Is(err, service.ErrUnauthorized) {
		response.WriteJSON(w, http.StatusForbidden, response.APIResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	if errors.Is(err, service.ErrProjectNameRequired) ||
		errors.Is(err, service.ErrOwnerIDRequired) ||
		errors.Is(err, service.ErrTaskTitleRequired) ||
		errors.Is(err, service.ErrInvalidTaskStatus) {

		response.WriteJSON(w, http.StatusBadRequest, response.APIResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	response.WriteJSON(w, http.StatusInternalServerError, response.APIResponse{
		Status:  "error",
		Message: "internal server error",
	})
}