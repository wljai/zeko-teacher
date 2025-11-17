package handlers

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
	"strings"
	"zeko-teacher/internal/config"
	"zeko-teacher/internal/services"
	"zeko-teacher/pkg/response"
)

type MenuHandler struct {
	config     *config.Config
	db         *gorm.DB
	authClient *services.AuthClient
}

func NewMenuHandler(cfg *config.Config, db *gorm.DB, client *services.AuthClient) *MenuHandler {
	return &MenuHandler{
		config:     cfg,
		db:         db,
		authClient: client,
	}
}

func (h *MenuHandler) MenuTree(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	// 提取Bearer token
	parts := strings.Split(authHeader, " ")
	tokenString := parts[1]
	menus, err := h.authClient.QueryMenu(tokenString, h.config.AppId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.Unauthorized(err.Error()))
		c.Abort()
		return
	}
	c.JSON(http.StatusOK, response.Success(menus))
}
