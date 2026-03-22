package handler

import (
	"encoding/json"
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
		HandleError(w, err)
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
		HandleError(w, err)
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
	switch r.Method {
	case http.MethodGet:
		h.GetProfile(w, r)
	case http.MethodPut:
		h.UpdateProfile(w, r)
	case http.MethodDelete:
		h.DeleteAccount(w, r)
	default:
		response.WriteJSON(w, http.StatusMethodNotAllowed, response.APIResponse{
			Status:  "error",
			Message: "Method not allowed",
		})
	}
}

func (h *UserHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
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
		HandleError(w, err)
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

type UpdateProfileRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (h *UserHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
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

	defer r.Body.Close()

	var req UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.APIResponse{
			Status:  "error",
			Message: "Invalid JSON",
		})
		return
	}

	user, err := h.userService.UpdateProfile(r.Context(), userID, req.Name, req.Email)
	if err != nil {
		HandleError(w, err)
		return
	}

	responseUser := UserResponse{
		ID:        user.ID.String(),
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.Format("2006-01-02 15:04:05"),
	}

	response.WriteJSON(w, http.StatusOK, response.APIResponse{
		Status:  "success",
		Message: "Profile updated successfully",
		Data:    responseUser,
	})
}

func (h *UserHandler) DeleteAccount(w http.ResponseWriter, r *http.Request) {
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

	err = h.userService.DeleteAccount(r.Context(), userID)
	if err != nil {
		HandleError(w, err)
		return
	}

	response.WriteJSON(w, http.StatusOK, response.APIResponse{
		Status:  "success",
		Message: "Account deleted successfully",
	})
}
