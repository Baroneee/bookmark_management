package api

import (
	"fmt"
	"net/http"

	"github.com/Baroneee/EBVN_Assignment_1/docs"
	_ "github.com/Baroneee/EBVN_Assignment_1/docs"
	"github.com/Baroneee/EBVN_Assignment_1/internal/app/handler"
	userhandler "github.com/Baroneee/EBVN_Assignment_1/internal/app/handler/user"
	"github.com/Baroneee/EBVN_Assignment_1/internal/app/repository"
	userRepository "github.com/Baroneee/EBVN_Assignment_1/internal/app/repository/user"
	"github.com/Baroneee/EBVN_Assignment_1/internal/app/service"
	userService "github.com/Baroneee/EBVN_Assignment_1/internal/app/service/user"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

// Engine starts the HTTP server and handles HTTP requests.
type Engine interface {
	Start() error
	ServerHTTP(w http.ResponseWriter, r *http.Request)
}

type handlers struct {
	healthCheck handler.HealthCheck
	shortenURL  handler.ShortenLink
	userHandler userhandler.Handler
}

// engine is the Gin-based implementation of Engine.
type engine struct {
	app         *gin.Engine
	cfg         *Config
	redisClient *redis.Client
	handler     *handlers
	sqldb 	   *gorm.DB
}

// NewEngine creates an HTTP engine configured with cfg.
func NewEngine(cfg *Config, redisClient *redis.Client, sqldb *gorm.DB) Engine {
	e := &engine{
		app:         gin.Default(),
		cfg:         cfg,
		redisClient: redisClient,
		sqldb:       sqldb,
	}
	e.handler = e.initHandler()
	e.initRoutes()
	return e
}

// Start runs the HTTP server on the configured application port.
func (e *engine) Start() error {
	return e.app.Run(fmt.Sprintf(":%d", e.cfg.AppPort))
}

// ServerHTTP serves an HTTP request through the configured Gin engine.
func (e *engine) ServerHTTP(w http.ResponseWriter, r *http.Request) {
	e.app.ServeHTTP(w, r)
}

// initRoutes registers the application's HTTP routes.
func (e *engine) initRoutes() {
	e.app.GET("/health", e.handler.healthCheck.Check)

	docs.SwaggerInfo.BasePath = e.cfg.BasePath
	e.app.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1Routes := e.app.Group("/v1")
	{
		v1Routes.POST("/links/shorten", e.handler.shortenURL.CreateShortenLink)
		v1Routes.GET("/links/redirect/:code", e.handler.shortenURL.Redirect)

		v1Routes.POST("/users/register", e.handler.userHandler.Register)
	}
}

// initHandler initializes the repositories, services, and handlers.
func (e *engine) initHandler() *handlers {
	healthCheckSvc := service.NewHealthCheck(
		e.cfg.ServiceName,
		e.cfg.InstanceID,
		e.redisClient,
	)

	urlStorageRepo := repository.NewURLStorage(e.redisClient)
	shortenURLSvc := service.NewShortenURL(urlStorageRepo)

	// user
	userRepo := userRepository.NewUserRepository(e.sqldb)
	userSvc := userService.NewService(userRepo)

	return &handlers{
		healthCheck: handler.NewHealthCheck(healthCheckSvc),
		shortenURL:  handler.NewShortenURL(shortenURLSvc),
		userHandler: userhandler.NewHandler(userSvc),
	}
}
