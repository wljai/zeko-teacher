package handlers

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
	"zeko-teacher/internal/config"
	"zeko-teacher/internal/models"
	"zeko-teacher/pkg/response"
)

type DictHandler struct {
	config *config.Config
	db     *gorm.DB
}

func NewDictHandler(cfg *config.Config, db *gorm.DB) *DictHandler {
	return &DictHandler{
		config: cfg,
		db:     db,
	}
}

func (h *DictHandler) DictByType(c *gin.Context) {
	dictType := c.DefaultQuery("dictType", "")
	if dictType == "" {
		c.JSON(http.StatusOK, response.BadRequest("dictType is null"))
		c.Abort()
		return
	}
	var dictList []models.Dict
	if err := h.db.Model(&models.Dict{}).Where("dict_type = ?", dictType).Find(&dictList).Error; err != nil {
		c.JSON(http.StatusInternalServerError, response.InternalServerError("查询失败"))
		c.Abort()
		return
	}
	c.JSON(http.StatusOK, response.Success(dictList))
}
