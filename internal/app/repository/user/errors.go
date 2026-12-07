package user

import (
	"errors"
	"strings"

	"github.com/Baroneee/EBVN_Assignment_1/pkg/sqldb"
)

var (
	ErrDuplicateUsername = errors.New("username already exists")
	ErrDuplicateEmail    = errors.New("email already exists")
)

func FilterErrDuplicateUsername(err error) (bool, error) {
	return isUniqueConstraint(err, "uni_users_username", "users.username"), ErrDuplicateUsername
}

func FilterErrDuplicateEmail(err error) (bool, error) {
	return isUniqueConstraint(err, "uni_users_email", "users.email"), ErrDuplicateEmail
}

func isUniqueConstraint(err error, constraint, sqliteColumn string) bool {
	message := strings.ToLower(err.Error())
	return strings.Contains(message, constraint) ||
		strings.Contains(message, "unique constraint failed: "+sqliteColumn)
}

var ErrFilterList = []sqldb.Filter{
	FilterErrDuplicateUsername,
	FilterErrDuplicateEmail,
}