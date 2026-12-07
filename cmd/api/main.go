package main

import (
	"github.com/Baroneee/EBVN_Assignment_1/internal/api"
	"github.com/Baroneee/EBVN_Assignment_1/internal/app/model"
	"github.com/Baroneee/EBVN_Assignment_1/pkg/redis"
	"github.com/Baroneee/EBVN_Assignment_1/pkg/sqldb"
)

// @title Bookmark Management API
// @version 0.0.2
// @description This is a simple bookmark management API.
// @BasePath /
// main starts the bookmark management API.
func main() {
	cfg, err := api.NewConfig()
	if err != nil {
		panic(err)
	}

	redisClient, err := redis.NewClient("")
	if err != nil {
		panic(err)
	}

	sqlDB, err := sqldb.NewClient("")
	if err != nil {
		panic(err)
	}
	sqlDB.AutoMigrate(&model.User{})

	app := api.NewEngine(cfg, redisClient, sqlDB)
	err = app.Start()
	if err != nil {
		panic(err)
	}
}
