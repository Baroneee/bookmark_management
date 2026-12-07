package user

import (
	"errors"
	"net/http"

	userRepository "github.com/Baroneee/EBVN_Assignment_1/internal/app/repository/user"
	"github.com/Baroneee/EBVN_Assignment_1/pkg/response"
	"github.com/gin-gonic/gin"
)

type registerInput struct {
	DisplayName string `json:"display_name" binding:"required,gt=0"`
	Username    string `json:"username" binding:"required,gt=0"`
	Password    string `json:"password" binding:"required,gte=8"`
	Email       string `json:"email" binding:"required,email"`
}

//Register Create a new user
// @Summary Create a new user
// @Description Create a new user
// @Tags user
// @Accept application/json
// @Produce application/json
// @Param input body registerInput true "Input required"
// @Success 200 {object} object{data=model.User, message=string} "Success"
// @Router /v1/users/register [post]
func (h *userHandler) Register(c *gin.Context) {
	input := &registerInput{}
	if err := c.ShouldBindJSON(input); err != nil {
		c.JSON(http.StatusBadRequest, response.BadRequestResponse)
		return
	}

	user, err := h.service.Register(c.Request.Context(), input.DisplayName, input.Username, input.Password, input.Email)
	switch {
	case errors.Is(err, userRepository.ErrDuplicateUsername), errors.Is(err, userRepository.ErrDuplicateEmail):
		c.JSON(http.StatusBadRequest, &response.Message{
			Message: err.Error(),
		})
		return
	case errors.Is(err, nil):
	default:
		c.JSON(http.StatusInternalServerError, response.InternalErrResponse)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":    user,
		"message": "User registered successfully",
	})
}