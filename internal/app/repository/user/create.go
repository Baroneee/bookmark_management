package user

import (
	"context"

	"github.com/Baroneee/EBVN_Assignment_1/internal/app/model"
	"github.com/Baroneee/EBVN_Assignment_1/pkg/sqldb"
)

// CreateUser inserts user and maps recognized database constraint errors.
func (u *userRepository) CreateUser(ctx context.Context, user *model.User) error {
	if err := u.db.WithContext(ctx).Create(user).Error; err != nil {
		return sqldb.CatchDBErr(ErrFilterList, err)
	}
	return nil
}
