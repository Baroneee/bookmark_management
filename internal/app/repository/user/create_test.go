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
		setupDB   func(t *testing.T) *gorm.DB	
		
		inputModelUser *model.User

		expectedErrStr error
		verifyFunc func(db *gorm.DB, inputUsername, inputEmail string)
	}{
		{
			name : "normal case: create user successfully",
			setupDB: func(t *testing.T) *gorm.DB {
				return fixtures.NewFixture(t, &fixtures.UserCommonTestDB{})
			},
			inputModelUser: &model.User{
				ID: "3d64662d-8498-4390-8cbf-9e34081980e7",
				Username: "testuser2",
				Email:    "hehe1@haha12.com",
				DisplayName: "Test User",
				Password: "testuser",
			},

			verifyFunc: func(db *gorm.DB, inputUsername, inputEmail string) {
				user := &model.User{}
				err := db.Where("username = ?", inputUsername).First(&user).Error
				assert.Nil(t,err)
				assert.Equal(t, inputUsername, user.Username)
				assert.Equal(t, inputEmail, user.Email)
			},

		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()
			mockDB := tc.setupDB(t)

			testRepo := NewUserRepository(mockDB)

			err := testRepo.CreateUser(ctx, tc.inputModelUser)
			assert.ErrorIs(t, tc.expectedErrStr, err)
			if tc.verifyFunc != nil {
				tc.verifyFunc(mockDB, tc.inputModelUser.Username, tc.inputModelUser.Email)
			}
		})
	}
}