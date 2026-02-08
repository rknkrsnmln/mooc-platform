package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/rknkrsnmln/mooc-platform/helper"
	"github.com/rknkrsnmln/mooc-platform/user"
	"net/http"
)

type UserHandler struct {
	userService user.Service
}

func NewUserHandler(userService user.Service) *UserHandler {
	return &UserHandler{userService}
}

func (h *UserHandler) RegisterUser(c *gin.Context) {
	var input user.RegisterUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, helper.APIResponse("Validation Failed", 400, "error", err.Error()))
		return
	}

	newUser, err := h.userService.RegisterUser(input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, helper.APIResponse("Register Failed", 500, "error", nil))
		return
	}

	c.JSON(http.StatusOK, helper.APIResponse("Account Created", 200, "success", newUser))
}
