package user

import (
	"context"

	"github.com/Baroneee/EBVN_Assignment_1/internal/app/model"
	"gorm.io/gorm"
)

// Repository defines persistence operations for users.
type Repository interface {
	// CreateUser stores a new user.
	CreateUser(ctx context.Context, user *model.User) error
}

type userRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a user repository backed by db.
func NewUserRepository(db *gorm.DB) Repository {
	return &userRepository{
		db: db,
	}
}
