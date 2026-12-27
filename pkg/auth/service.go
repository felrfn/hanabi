package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/felrfn/hanabi/pkg/models"
	"github.com/felrfn/hanabi/pkg/sqlite"
)

type Service struct {
	store *sqlite.Store
}

func NewService(store *sqlite.Store) *Service {
	return &Service{store: store}
}

func HashPassword(password string) (string, error) {
	if len(password) < 8 {
		return "", errors.New("password must be at least 8 characters")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func (s *Service) Login(ctx context.Context, username, password string) (models.Admin, error) {
	admin, err := s.store.AdminByUsername(ctx, strings.TrimSpace(username))
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return models.Admin{}, ErrInvalidCredentials
		}
		return models.Admin{}, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(password)); err != nil {
		return models.Admin{}, ErrInvalidCredentials
	}
	return admin, nil
}

func (s *Service) VerifyPassword(admin models.Admin, password string) error {
	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(password)); err != nil {
		return ErrInvalidCredentials
	}
	return nil
}

func (s *Service) ChangePassword(ctx context.Context, admin models.Admin, currentPassword, newPassword string) error {
	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(currentPassword)); err != nil {
		return ErrInvalidCredentials
	}
	hash, err := HashPassword(newPassword)
	if err != nil {
		return err
	}
	if err := s.store.UpdateAdminPassword(ctx, admin.ID, hash, time.Now()); err != nil {
		return err
	}
	return s.store.LogActivity(ctx, admin.WorkspaceID, admin.Username, "admin.password_changed", "admin", admin.ID, nil)
}
