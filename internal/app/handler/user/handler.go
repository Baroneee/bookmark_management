package user

import (
	"github.com/Baroneee/EBVN_Assignment_1/internal/app/service/user"
	"github.com/gin-gonic/gin"
)

// Handler serves user-related HTTP requests.
type Handler interface {
	Register(c *gin.Context)
}

type userHandler struct {
	service user.Service
}

// NewHandler creates a user handler backed by service.
func NewHandler(service user.Service) Handler {
	return &userHandler{
		service: service,
	}
}
