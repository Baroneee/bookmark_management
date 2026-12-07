package user

import (
	"context"

	"github.com/Baroneee/EBVN_Assignment_1/internal/app/model"
	"github.com/Baroneee/EBVN_Assignment_1/internal/app/repository/user"
)

// Service defines user registration operations.
type Service interface {
	Register(ctx context.Context, displayName, username, password, email string) (*model.User, error)
}

type userService struct {
	repo user.Repository
}

// NewService creates a user service backed by repo.
func NewService(repo user.Repository) Service {
	return &userService{
		repo: repo,
	}
}
