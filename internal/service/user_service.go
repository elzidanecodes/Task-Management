package service

import (
	"context"
	"errors"
	"github.com/elzidanecodes/Task-Management/internal/model"
	"github.com/elzidanecodes/Task-Management/internal/repository"
	"github.com/elzidanecodes/Task-Management/internal/utils"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"net/mail"
	"time"
)

var (
	ErrUserNotFound = errors.New("user not found")
)

type UserService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) Register(ctx context.Context, name string, email string, plainPassword string) (*model.User, error) {

	if name == "" || email == "" || plainPassword == "" {
		return nil, errors.New("nama, email dan password tidak boleh kosong")
	}

	if !isValidEmail(email) {
		return nil, errors.New("format email tidak valid")
	}

	if len(plainPassword) < 8 {
		return nil, errors.New("password harus minimal 8 karakter")
	}

	existingUser, err := s.repo.GetByEmail(ctx, email)
	if err == nil && existingUser != nil {
		return nil, errors.New("email sudah terdaftar")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)

	if err != nil {
		return nil, err
	}

	newUser := &model.User{
		ID:           uuid.New(),
		Name:         name,
		Email:        email,
		PasswordHash: string(hashedPassword),
		CreatedAt:    time.Now().UTC(),
	}

	err = s.repo.Create(ctx, newUser)
	if err != nil {
		return nil, err
	}

	return newUser, nil
}

func (s *UserService) Login(ctx context.Context, email string, plainPassword string) (string, error) {

	if email == "" || plainPassword == "" {
		return "", errors.New("email dan password tidak boleh kosong")
	}

	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		return "", errors.New("email dan password salah")
	}

	if user == nil {
		return "", errors.New("email dan password salah")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(plainPassword))
	if err != nil {
		return "", errors.New("email dan password salah")
	}

	token, err := utils.GenerateToken(user.ID, user.Email)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (s *UserService) GetProfile(ctx context.Context, userID uuid.UUID) (*model.User, error) {
	if userID == uuid.Nil {
		return nil, errors.New("user ID tidak valid")
	}

	user, err := s.repo.GetByID(ctx, userID)

	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, ErrUserNotFound
	}

	return user, nil
}

func (s *UserService) UpdateProfile(ctx context.Context, userID uuid.UUID, name string, email string) (*model.User, error) {
	if name == "" || email == "" {
		return nil, errors.New("nama dan email tidak boleh kosong")
	}

	if !isValidEmail(email) {
		return nil, errors.New("format email tidak valid")
	}

	user, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, ErrUserNotFound
	}

	// Cek jika email berubah, pastikan email baru belum terdaftar
	if user.Email != email {
		existingUser, err := s.repo.GetByEmail(ctx, email)
		if err == nil && existingUser != nil {
			return nil, errors.New("email sudah terdaftar")
		}
	}

	user.Name = name
	user.Email = email

	if err := s.repo.Update(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) DeleteAccount(ctx context.Context, userID uuid.UUID) error {
	user, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	if user == nil {
		return ErrUserNotFound
	}

	return s.repo.Delete(ctx, userID)
}

func isValidEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}
