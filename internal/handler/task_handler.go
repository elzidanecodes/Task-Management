package handler

import (
	"encoding/json"
	"net/http"

	"github.com/elzidanecodes/Task-Management/internal/middleware"
	"github.com/elzidanecodes/Task-Management/internal/response"
	"github.com/elzidanecodes/Task-Management/internal/service"
	"github.com/google/uuid"
)

type TaskHandler struct {
	service *service.TaskService
}

type CreateTaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type TaskResponse struct {
	ID          string  `json:"id"`
	ProjectID   string  `json:"project_id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Status      string  `json:"status"`
	AssigneeID  *string `json:"assignee_id,omitempty"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

func NewTaskHandler(service *service.TaskService) *TaskHandler {
	return &TaskHandler{
		service: service,
	}
}

func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {

	// Validasi user sudah login
	userIDValue := r.Context().Value(middleware.UserIDKey)
	userIDStr, ok := userIDValue.(string)
	if !ok || userIDStr == "" {
		response.WriteJSON(w, http.StatusUnauthorized, response.APIResponse{
			Status:  "error",
			Message: "unauthorized",
		})
		return
	}

	// Parse project ID dari URL path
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

	defer r.Body.Close()

	var req CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.APIResponse{
			Status:  "error",
			Message: "invalid JSON",
		})
		return
	}

	task, err := h.service.CreateTask(r.Context(), projectID, req.Title, req.Description)
	if err != nil {
		HandleError(w, err)
		return
	}

	var assigneeID *string
	if task.AssigneeID != nil {
		s := task.AssigneeID.String()
		assigneeID = &s
	}

	responseTask := TaskResponse{
		ID:          task.ID.String(),
		ProjectID:   task.ProjectID.String(),
		Title:       task.Title,
		Description: task.Description,
		Status:      string(task.Status),
		AssigneeID:  assigneeID,
		CreatedAt:   task.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   task.UpdatedAt.Format("2006-01-02 15:04:05"),
	}

	response.WriteJSON(w, http.StatusCreated, response.APIResponse{
		Status:  "success",
		Message: "task created successfully",
		Data:    responseTask,
	})
}

func (h *TaskHandler) ListTasksByProject(w http.ResponseWriter, r *http.Request) {

	// Validasi user sudah login
	userIDValue := r.Context().Value(middleware.UserIDKey)
	userIDStr, ok := userIDValue.(string)
	if !ok || userIDStr == "" {
		response.WriteJSON(w, http.StatusUnauthorized, response.APIResponse{
			Status:  "error",
			Message: "unauthorized",
		})
		return
	}

	// Parse project ID dari URL path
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

	tasks, err := h.service.ListTasksByProject(r.Context(), projectID)
	if err != nil {
		HandleError(w, err)
		return
	}

	responseTasks := make([]TaskResponse, len(tasks))
	for i, task := range tasks {
		var assigneeID *string
		if task.AssigneeID != nil {
			s := task.AssigneeID.String()
			assigneeID = &s
		}

		responseTasks[i] = TaskResponse{
			ID:          task.ID.String(),
			ProjectID:   task.ProjectID.String(),
			Title:       task.Title,
			Description: task.Description,
			Status:      string(task.Status),
			AssigneeID:  assigneeID,
			CreatedAt:   task.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:   task.UpdatedAt.Format("2006-01-02 15:04:05"),
		}
	}

	response.WriteJSON(w, http.StatusOK, response.APIResponse{
		Status:  "success",
		Message: "tasks retrieved successfully",
		Data:    responseTasks,
	})
}

func (h *TaskHandler) Tasks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.ListTasksByProject(w, r)
	case http.MethodPost:
		h.CreateTask(w, r)
	default:
		response.WriteJSON(w, http.StatusMethodNotAllowed, response.APIResponse{
			Status:  "error",
			Message: "method not allowed",
		})
	}
}

type UpdateTaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

func (h *TaskHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	taskIDStr := r.PathValue("taskID")
	if taskIDStr == "" {
		response.WriteJSON(w, http.StatusBadRequest, response.APIResponse{
			Status:  "error",
			Message: "task ID is required",
		})
		return
	}

	taskID, err := uuid.Parse(taskIDStr)
	if err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.APIResponse{
			Status:  "error",
			Message: "invalid task ID format",
		})
		return
	}

	task, err := h.service.GetTask(r.Context(), taskID)
	if err != nil {
		HandleError(w, err)
		return
	}

	var assigneeID *string
	if task.AssigneeID != nil {
		s := task.AssigneeID.String()
		assigneeID = &s
	}

	responseTask := TaskResponse{
		ID:          task.ID.String(),
		ProjectID:   task.ProjectID.String(),
		Title:       task.Title,
		Description: task.Description,
		Status:      string(task.Status),
		AssigneeID:  assigneeID,
		CreatedAt:   task.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   task.UpdatedAt.Format("2006-01-02 15:04:05"),
	}

	response.WriteJSON(w, http.StatusOK, response.APIResponse{
		Status:  "success",
		Message: "task retrieved successfully",
		Data:    responseTask,
	})
}

func (h *TaskHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	// Validasi user sudah login
	userIDValue := r.Context().Value(middleware.UserIDKey)
	userIDStr, ok := userIDValue.(string)
	if !ok || userIDStr == "" {
		response.WriteJSON(w, http.StatusUnauthorized, response.APIResponse{
			Status:  "error",
			Message: "unauthorized",
		})
		return
	}

	taskIDStr := r.PathValue("taskID")
	taskID, err := uuid.Parse(taskIDStr)
	if err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.APIResponse{
			Status:  "error",
			Message: "invalid task ID format",
		})
		return
	}

	defer r.Body.Close()

	var req UpdateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.APIResponse{
			Status:  "error",
			Message: "invalid JSON",
		})
		return
	}

	task, err := h.service.UpdateTask(r.Context(), taskID, req.Title, req.Description, req.Status)
	if err != nil {
		HandleError(w, err)
		return
	}

	var assigneeID *string
	if task.AssigneeID != nil {
		s := task.AssigneeID.String()
		assigneeID = &s
	}

	responseTask := TaskResponse{
		ID:          task.ID.String(),
		ProjectID:   task.ProjectID.String(),
		Title:       task.Title,
		Description: task.Description,
		Status:      string(task.Status),
		AssigneeID:  assigneeID,
		CreatedAt:   task.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   task.UpdatedAt.Format("2006-01-02 15:04:05"),
	}

	response.WriteJSON(w, http.StatusOK, response.APIResponse{
		Status:  "success",
		Message: "task updated successfully",
		Data:    responseTask,
	})
}

func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	// Validasi user sudah login
	userIDValue := r.Context().Value(middleware.UserIDKey)
	userIDStr, ok := userIDValue.(string)
	if !ok || userIDStr == "" {
		response.WriteJSON(w, http.StatusUnauthorized, response.APIResponse{
			Status:  "error",
			Message: "unauthorized",
		})
		return
	}

	taskIDStr := r.PathValue("taskID")
	taskID, err := uuid.Parse(taskIDStr)
	if err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.APIResponse{
			Status:  "error",
			Message: "invalid task ID format",
		})
		return
	}

	err = h.service.DeleteTask(r.Context(), taskID)
	if err != nil {
		HandleError(w, err)
		return
	}

	response.WriteJSON(w, http.StatusOK, response.APIResponse{
		Status:  "success",
		Message: "task deleted successfully",
	})
}

func (h *TaskHandler) TaskByID(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.GetTask(w, r)
	case http.MethodPut:
		h.UpdateTask(w, r)
	case http.MethodDelete:
		h.DeleteTask(w, r)
	default:
		response.WriteJSON(w, http.StatusMethodNotAllowed, response.APIResponse{
			Status:  "error",
			Message: "method not allowed",
		})
	}
}
