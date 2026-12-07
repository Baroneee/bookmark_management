package user

import (
	"github.com/Baroneee/EBVN_Assignment_1/internal/app/service/user"
	"github.com/gin-gonic/gin"
)

type Handler interface {
	Register(c *gin.Context)
}

type userHandler struct {
	service user.Service
}

func NewHandler(service user.Service) Handler {
	return &userHandler{
		service: service,
	}
}