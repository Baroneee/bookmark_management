package main

import (
	"github.com/Baroneee/EBVN_Assignment_1/internal/app/model"
	"github.com/Baroneee/EBVN_Assignment_1/pkg/sqldb"
)

// main exercises the configured Redis clients.
func main() {
	db, err := sqldb.NewClient("")
	if err != nil {
		panic(err)
	}

	db.AutoMigrate(&model.User{})
	db.Create(&model.User{
		Username: "admin2",
		Password: "admin2",
		DisplayName: "Admin 2",
		Email: "chibao1@example.com",
	})
}
