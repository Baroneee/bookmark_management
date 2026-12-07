package user

import (
	"context"

	"github.com/Baroneee/EBVN_Assignment_1/internal/app/model"
	"github.com/Baroneee/EBVN_Assignment_1/pkg/utils"
)

func (u *userService) Register(ctx context.Context, displayName, username, password, email string) (*model.User, error) {
	hashPwd := utils.HashString(password)

	user := &model.User{
		DisplayName: displayName,
		Username:    username,
		Password:    hashPwd,
		Email:       email,
	}

	return user, u.repo.CreateUser(ctx, user)
}