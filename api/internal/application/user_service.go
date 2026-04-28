package application

import (
	"context"

	"auth-lab/internal/domain"
	"auth-lab/internal/ports"
	"github.com/google/uuid"
)

type UserService interface {
	CreateUser(ctx context.Context, user *domain.User) error
	GetUserByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	GetUsers(ctx context.Context) ([]*domain.User, error)
}

type userService struct {
	repo ports.UserRepository
}

func NewUserService(repo ports.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) CreateUser(ctx context.Context, user *domain.User) error {
	if user.Email == "" || user.ExternalID == "" {
		return domain.ErrInvalidUser
	}
	return s.repo.CreateUser(ctx, user)
}

func (s *userService) GetUserByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	return s.repo.GetUserByID(ctx, id)
}

func (s *userService) GetUsers(ctx context.Context) ([]*domain.User, error) {
	return s.repo.GetUsers(ctx)
}
