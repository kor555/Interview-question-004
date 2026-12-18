package handler

import (
	"api/internal/core/entity"
	"api/internal/core/port"
	"api/internal/utils"
	"api/pkg/constant"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type HttpUserHandler struct {
	UserService port.UserService
}

func NewUserHandler(userService port.UserService) *HttpUserHandler {
	return &HttpUserHandler{
		UserService: userService,
	}
}

func (h *HttpUserHandler) SaveUser(c *gin.Context) {
	var userEntity *entity.User
	if err := c.ShouldBindJSON(&userEntity); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	savedUser, err := h.UserService.SaveUser(userEntity)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, utils.BuildResponse(constant.Success, savedUser))
}

func (h *HttpUserHandler) GetUserById(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	user, err := h.UserService.GetUserById(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, utils.BuildResponse(constant.Success, user))
}
