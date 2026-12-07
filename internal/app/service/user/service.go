package user

import (
	"context"

	"github.com/Baroneee/EBVN_Assignment_1/internal/app/model"
	"github.com/Baroneee/EBVN_Assignment_1/internal/app/repository/user"
)

type Service interface {
	Register(ctx context.Context, displayName, username, password, email string) (*model.User, error)
}

type userService struct {
	repo user.Repository
}

func NewService(repo user.Repository) Service {
	return &userService{
		repo: repo,
	}
}