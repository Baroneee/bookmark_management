package user

import (
	"testing"

	"github.com/Baroneee/EBVN_Assignment_1/internal/app/model"
	"github.com/Baroneee/EBVN_Assignment_1/internal/test/data/fixtures"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

func TestUserRepository_CreateUser(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name    string
		setupDB func(t *testing.T) *gorm.DB

		inputModelUser *model.User

		expectedErr error
		verifyFunc  func(db *gorm.DB, inputUsername, inputEmail string)
	}{
		{
			name: "normal case: create user successfully",
			setupDB: func(t *testing.T) *gorm.DB {
				return fixtures.NewFixture(t, &fixtures.UserCommonTestDB{})
			},
			inputModelUser: &model.User{
				ID:          "3d64662d-8498-4390-8cbf-9e34081980e7",
				Username:    "testuser2",
				Email:       "hehe1@haha12.com",
				DisplayName: "Test User",
				Password:    "testuser",
			},

			verifyFunc: func(db *gorm.DB, inputUsername, inputEmail string) {
				user := &model.User{}
				err := db.Where("username = ?", inputUsername).First(&user).Error
				assert.Nil(t, err)
				assert.Equal(t, inputUsername, user.Username)
				assert.Equal(t, inputEmail, user.Email)
			},
		},
		{
			name: "duplicate username returns mapped error",
			setupDB: func(t *testing.T) *gorm.DB {
				return fixtures.NewFixture(t, &fixtures.UserCommonTestDB{})
			},
			inputModelUser: &model.User{
				ID:       "3d64662d-8498-4390-8cbf-9e34081980f0",
				Username: "testuser",
				Email:    "new@example.com",
			},
			expectedErr: ErrDuplicateUsername,
		},
		{
			name: "duplicate email returns mapped error",
			setupDB: func(t *testing.T) *gorm.DB {
				return fixtures.NewFixture(t, &fixtures.UserCommonTestDB{})
			},
			inputModelUser: &model.User{
				ID:       "3d64662d-8498-4390-8cbf-9e34081980f1",
				Username: "newuser",
				Email:    "hehe@haha.com",
			},
			expectedErr: ErrDuplicateEmail,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()
			mockDB := tc.setupDB(t)

			testRepo := NewUserRepository(mockDB)

			err := testRepo.CreateUser(ctx, tc.inputModelUser)
			if tc.expectedErr != nil {
				assert.ErrorIs(t, err, tc.expectedErr)
			} else {
				assert.NoError(t, err)
			}
			if tc.verifyFunc != nil {
				tc.verifyFunc(mockDB, tc.inputModelUser.Username, tc.inputModelUser.Email)
			}
		})
	}
}
