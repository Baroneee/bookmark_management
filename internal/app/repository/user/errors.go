package user

import (
	"errors"
	"strings"

	"github.com/Baroneee/EBVN_Assignment_1/pkg/sqldb"
)

var (
	// ErrDuplicateUsername indicates that a username is already registered.
	ErrDuplicateUsername = errors.New("username already exists")
	// ErrDuplicateEmail indicates that an email address is already registered.
	ErrDuplicateEmail = errors.New("email already exists")
)

// FilterErrDuplicateUsername recognizes duplicate-username errors from supported databases.
func FilterErrDuplicateUsername(err error) (bool, error) {
	return isUniqueConstraint(err, "uni_users_username", "users.username"), ErrDuplicateUsername
}

// FilterErrDuplicateEmail recognizes duplicate-email errors from supported databases.
func FilterErrDuplicateEmail(err error) (bool, error) {
	return isUniqueConstraint(err, "uni_users_email", "users.email"), ErrDuplicateEmail
}

func isUniqueConstraint(err error, constraint, sqliteColumn string) bool {
	message := strings.ToLower(err.Error())
	return strings.Contains(message, constraint) ||
		strings.Contains(message, "unique constraint failed: "+sqliteColumn)
}

// ErrFilterList contains the database error filters used by the user repository.
var ErrFilterList = []sqldb.Filter{
	FilterErrDuplicateUsername,
	FilterErrDuplicateEmail,
}
