package handler

import (
	"encoding/json"
	"net/http"

	"github.com/elzidanecodes/Task-Management/internal/middleware"
	"github.com/elzidanecodes/Task-Management/internal/response"
	"github.com/elzidanecodes/Task-Management/internal/service"
	"github.com/google/uuid"
)

type ProjectHandler struct {
	service *service.ProjectService
}

type CreateProjectRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type ProjectResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
}

func NewProjectHandler(service *service.ProjectService) *ProjectHandler {
	return &ProjectHandler{
		service: service,
	}
}

func (h *ProjectHandler) CreateProject(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		response.WriteJSON(w, http.StatusMethodNotAllowed, response.APIResponse{
			Status:  "error",
			Message: "method not allowed",
		})
		return
	}

	userIDValue := r.Context().Value(middleware.UserIDKey)
	userIDStr, ok := userIDValue.(string)
	if !ok || userIDStr == "" {
		response.WriteJSON(w, http.StatusUnauthorized, response.APIResponse{
			Status:  "error",
			Message: "unauthorized",
		})
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		response.WriteJSON(w, http.StatusUnauthorized, response.APIResponse{
			Status:  "error",
			Message: "invalid user ID in token",
		})
		return
	}

	defer r.Body.Close()

	var req CreateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.APIResponse{
			Status:  "error",
			Message: "invalid JSON",
		})
		return
	}

	project, err := h.service.CreateProject(r.Context(), req.Name, req.Description, userID)
	if err != nil {
		HandleError(w, err)
		return
	}

	responseProject := ProjectResponse{
		ID:          project.ID.String(),
		Name:        project.Name,
		Description: project.Description,
		CreatedAt:   project.CreatedAt.Format("2006-01-02 15:04:05"),
	}

	response.WriteJSON(w, http.StatusCreated, response.APIResponse{
		Status:  "success",
		Message: "project created successfully",
		Data:    responseProject,
	})
}

func (h *ProjectHandler) ListMyProjects(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteJSON(w, http.StatusMethodNotAllowed, response.APIResponse{
			Status:  "error",
			Message: "method not allowed",
		})
		return
	}

	userIDValue := r.Context().Value(middleware.UserIDKey)
	userIDStr, ok := userIDValue.(string)
	if !ok || userIDStr == "" {
		response.WriteJSON(w, http.StatusUnauthorized, response.APIResponse{
			Status:  "error",
			Message: "unauthorized",
		})
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		response.WriteJSON(w, http.StatusUnauthorized, response.APIResponse{
			Status:  "error",
			Message: "invalid user ID in token",
		})
		return
	}

	projects, err := h.service.ListMyProjects(r.Context(), userID)
	if err != nil {
		HandleError(w, err)
		return
	}

	responseProjects := make([]ProjectResponse, len(projects))
	for i, project := range projects {
		responseProjects[i] = ProjectResponse{
			ID:          project.ID.String(),
			Name:        project.Name,
			Description: project.Description,
			CreatedAt:   project.CreatedAt.Format("2006-01-02 15:04:05"),
		}
	}

	response.WriteJSON(w, http.StatusOK, response.APIResponse{
		Status:  "success",
		Message: "projects retrieved successfully",
		Data:    responseProjects,
	})
}

func (h *ProjectHandler) Projects(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.ListMyProjects(w, r)
	case http.MethodPost:
		h.CreateProject(w, r)
	default:
		response.WriteJSON(w, http.StatusMethodNotAllowed, response.APIResponse{
			Status:  "error",
			Message: "method not allowed",
		})
	}
}

func (h *ProjectHandler) GetProject(w http.ResponseWriter, r *http.Request) {
	projectIDStr := r.PathValue("projectID")
	if projectIDStr == "" {
		response.WriteJSON(w, http.StatusBadRequest, response.APIResponse{
			Status:  "error",
			Message: "project ID is required",
		})
		return
	}

	projectID, err := uuid.Parse(projectIDStr)
	if err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.APIResponse{
			Status:  "error",
			Message: "invalid project ID format",
		})
		return
	}

	project, err := h.service.GetProject(r.Context(), projectID)
	if err != nil {
		HandleError(w, err)
		return
	}

	responseProject := ProjectResponse{
		ID:          project.ID.String(),
		Name:        project.Name,
		Description: project.Description,
		CreatedAt:   project.CreatedAt.Format("2006-01-02 15:04:05"),
	}

	response.WriteJSON(w, http.StatusOK, response.APIResponse{
		Status:  "success",
		Message: "project retrieved successfully",
		Data:    responseProject,
	})
}

func (h *ProjectHandler) UpdateProject(w http.ResponseWriter, r *http.Request) {

	userIDValue := r.Context().Value(middleware.UserIDKey)
	userIDStr, ok := userIDValue.(string)
	if !ok || userIDStr == "" {
		response.WriteJSON(w, http.StatusUnauthorized, response.APIResponse{
			Status:  "error",
			Message: "unauthorized",
		})
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		response.WriteJSON(w, http.StatusUnauthorized, response.APIResponse{
			Status:  "error",
			Message: "invalid user ID in token",
		})
		return
	}

	projectIDStr := r.PathValue("projectID")
	projectID, err := uuid.Parse(projectIDStr)
	if err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.APIResponse{
			Status:  "error",
			Message: "invalid project ID format",
		})
		return
	}

	defer r.Body.Close()

	var req CreateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.APIResponse{
			Status:  "error",
			Message: "invalid JSON",
		})
		return
	}

	project, err := h.service.UpdateProject(r.Context(), projectID, req.Name, req.Description, userID)
	if err != nil {
		HandleError(w, err)
		return
	}

	responseProject := ProjectResponse{
		ID:          project.ID.String(),
		Name:        project.Name,
		Description: project.Description,
		CreatedAt:   project.CreatedAt.Format("2006-01-02 15:04:05"),
	}

	response.WriteJSON(w, http.StatusOK, response.APIResponse{
		Status:  "success",
		Message: "project updated successfully",
		Data:    responseProject,
	})
}

func (h *ProjectHandler) DeleteProject(w http.ResponseWriter, r *http.Request) {

	userIDValue := r.Context().Value(middleware.UserIDKey)
	userIDStr, ok := userIDValue.(string)
	if !ok || userIDStr == "" {
		response.WriteJSON(w, http.StatusUnauthorized, response.APIResponse{
			Status:  "error",
			Message: "unauthorized",
		})
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		response.WriteJSON(w, http.StatusUnauthorized, response.APIResponse{
			Status:  "error",
			Message: "invalid user ID in token",
		})
		return
	}

	projectIDStr := r.PathValue("projectID")
	projectID, err := uuid.Parse(projectIDStr)
	if err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.APIResponse{
			Status:  "error",
			Message: "invalid project ID format",
		})
		return
	}

	err = h.service.DeleteProject(r.Context(), projectID, userID)
	if err != nil {
		HandleError(w, err)
		return
	}

	response.WriteJSON(w, http.StatusOK, response.APIResponse{
		Status:  "success",
		Message: "project deleted successfully",
	})
}

func (h *ProjectHandler) ProjectByID(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.GetProject(w, r)
	case http.MethodPut:
		h.UpdateProject(w, r)
	case http.MethodDelete:
		h.DeleteProject(w, r)
	default:
		response.WriteJSON(w, http.StatusMethodNotAllowed, response.APIResponse{
			Status:  "error",
			Message: "method not allowed",
		})
	}
}
