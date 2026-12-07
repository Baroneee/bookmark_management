package user

import (
	"errors"
	"testing"
)

func TestDuplicateConstraintFilters(t *testing.T) {
	testCases := []struct {
		name          string
		message       string
		filter        func(error) (bool, error)
		expectedError error
	}{
		{
			name:          "PostgreSQL duplicate username",
			message:       `duplicate key value violates unique constraint "uni_users_username"`,
			filter:        FilterErrDuplicateUsername,
			expectedError: ErrDuplicateUsername,
		},
		{
			name:          "SQLite duplicate username",
			message:       "constraint failed: UNIQUE constraint failed: users.username (2067)",
			filter:        FilterErrDuplicateUsername,
			expectedError: ErrDuplicateUsername,
		},
		{
			name:          "PostgreSQL duplicate email",
			message:       `duplicate key value violates unique constraint "uni_users_email"`,
			filter:        FilterErrDuplicateEmail,
			expectedError: ErrDuplicateEmail,
		},
		{
			name:          "SQLite duplicate email",
			message:       "constraint failed: UNIQUE constraint failed: users.email (2067)",
			filter:        FilterErrDuplicateEmail,
			expectedError: ErrDuplicateEmail,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			matched, err := testCase.filter(errors.New(testCase.message))
			if !matched {
				t.Fatal("expected constraint to match")
			}
			if !errors.Is(err, testCase.expectedError) {
				t.Fatalf("expected %v, got %v", testCase.expectedError, err)
			}
		})
	}
}