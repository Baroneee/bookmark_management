package fixtures

import "github.com/Baroneee/EBVN_Assignment_1/internal/app/model"

type UserCommonTestDB struct {
	base
}

func (u *UserCommonTestDB) Migrate() error {
	return u.db.AutoMigrate(&model.User{})
}

func (u *UserCommonTestDB) GenerateData() error { 
	users := []*model.User{
		{
			ID: "3d64662d-8498-4390-8cbf-9e34081980e8",
			Username: "testuser",
			Email:    "hehe@haha.com",
			DisplayName: "Test User",
			Password: "testuser",
		},
		{
			ID: "3d64662d-8498-4390-8cbf-9e34081980e9",
			Username: "bob",
			Email:    "bob@example.com",
			DisplayName: "Bob",
			Password: "bob",
		},
	}
	return u.db.CreateInBatches(users, 10).Error
}