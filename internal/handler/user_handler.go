package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/elzidanecodes/Task-Management/internal/middleware"
	"github.com/elzidanecodes/Task-Management/internal/response"
	"github.com/elzidanecodes/Task-Management/internal/service"
	"github.com/google/uuid"
)

// DTO request registrasi
type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// DTO request login
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

// DTO response user
type UserResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	CreatedAt string `json:"created_at"`
}

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		response.WriteJSON(w, http.StatusMethodNotAllowed, response.APIResponse{
			Status:  "error",
			Message: "Method not allowed",
		})
		return
	}

	defer r.Body.Close()

	var req RegisterRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.APIResponse{
			Status:  "error",
			Message: "Invalid JSON",
		})
		return
	}

	newUser, err := h.userService.Register(r.Context(), req.Name, req.Email, req.Password)
	if err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.APIResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	responseUser := UserResponse{
		ID:        newUser.ID.String(),
		Name:      newUser.Name,
		Email:     newUser.Email,
		CreatedAt: newUser.CreatedAt.Format("2006-01-02 15:04:05"),
	}

	response.WriteJSON(w, http.StatusCreated, response.APIResponse{
		Status:  "success",
		Message: "User registered successfully",
		Data:    responseUser,
	})
}

func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.WriteJSON(w, http.StatusMethodNotAllowed, response.APIResponse{
			Status:  "error",
			Message: "Method not allowed",
		})
		return
	}

	defer r.Body.Close()

	var req LoginRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.APIResponse{
			Status:  "error",
			Message: "Invalid JSON",
		})
		return
	}

	token, err := h.userService.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		response.WriteJSON(w, http.StatusUnauthorized, response.APIResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	response.WriteJSON(w, http.StatusOK, response.APIResponse{
		Status:  "success",
		Message: "Login successful",
		Data: LoginResponse{
			Token: token,
		},
	})
}

func (h *UserHandler) Profile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteJSON(w, http.StatusMethodNotAllowed, response.APIResponse{
			Status:  "error",
			Message: "Method not allowed",
		})
		return
	}

	userIDValue := r.Context().Value(middleware.UserIDKey)
	userIDStr, ok := userIDValue.(string)
	if !ok || userIDStr == "" {
		response.WriteJSON(w, http.StatusUnauthorized, response.APIResponse{
			Status:  "error",
			Message: "Unauthorized",
		})
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		response.WriteJSON(w, http.StatusUnauthorized, response.APIResponse{
			Status:  "error",
			Message: "Invalid user ID in token",
		})
		return
	}

	profile, err := h.userService.GetProfile(r.Context(), userID)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			response.WriteJSON(w, http.StatusNotFound, response.APIResponse{
				Status:  "error",
				Message: "User not found",
			})
			return
		}
		response.WriteJSON(w, http.StatusInternalServerError, response.APIResponse{
			Status:  "error",
			Message: "Failed to retrieve profile",
		})
		return
	}

	responseUser := UserResponse{
		ID:        profile.ID.String(),
		Name:      profile.Name,
		Email:     profile.Email,
		CreatedAt: profile.CreatedAt.Format("2006-01-02 15:04:05"),
	}

	response.WriteJSON(w, http.StatusOK, response.APIResponse{
		Status:  "success",
		Message: "Profile retrieved successfully",
		Data:    responseUser,
	})
}
