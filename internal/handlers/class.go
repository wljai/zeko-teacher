package handlers

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
	"zeko-teacher/internal/config"
	"zeko-teacher/internal/dto"
	"zeko-teacher/internal/models"
	"zeko-teacher/internal/services"
	"zeko-teacher/pkg/response"
)

type ClassHandler struct {
	config     *config.Config
	db         *gorm.DB
	authClient *services.AuthClient
}

func NewClassHandler(cfg *config.Config, db *gorm.DB, client *services.AuthClient) *ClassHandler {
	return &ClassHandler{
		config:     cfg,
		db:         db,
		authClient: client,
	}
}

func (h *ClassHandler) ClassList(c *gin.Context) {
	var req dto.ClassPageReq
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.BadRequest(err.Error()))
		c.Abort()
		return
	}
	query := h.db.Model(&models.Class{})
	if req.Xk != "" {
		query = query.Where("xk = ?", req.Xk)
	}
	if req.ClassName != "" {
		query = query.Where("class_name like ?", "%"+req.ClassName+"%")
	}
	value, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusBadRequest, response.BadRequest("user not found"))
		c.Abort()
		return
	}
	userInfo := value.(*services.UserResponse)
	if userInfo.SuperAdmin != 1 && userInfo.Area != "" {
		query.Where("area_path LIKE ?", "%"+userInfo.Area+"%")
	}
	var total int64
	query.Count(&total)
	if total == 0 {
		c.JSON(http.StatusOK, response.Success(nil))
		c.Abort()
		return
	}
	page := req.PageBasic.Page
	pageSize := req.PageBasic.PageSize
	offset := (page - 1) * pageSize
	var targets []models.Class
	if err := query.Offset(offset).Limit(pageSize).Find(&targets).Error; err != nil {
		c.JSON(http.StatusInternalServerError, response.Unauthorized("查询失败"))
		c.Abort()
		return
	}
	var classResponses []dto.ClassResponse
	for _, class := range targets {
		classResponses = append(classResponses, dto.ToClassResponse(class))
	}
	c.JSON(http.StatusOK, response.PagedResponse{
		Code:    http.StatusOK,
		Message: "success",
		Data:    classResponses,
		Page:    page,
		Size:    pageSize,
		Total:   total,
	})
}

func (h *ClassHandler) CreateClass(c *gin.Context) {
	var req dto.ClassCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.BadRequest(err.Error()))
		c.Abort()
		return
	}
	value, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusBadRequest, response.BadRequest("user not found"))
		c.Abort()
		return
	}
	userInfo := value.(*services.UserResponse)

	class := models.Class{
		ClassName: req.ClassName,
		RoleType:  req.RoleType,
		Xk:        req.Xk,
		CreateBy:  userInfo.ID,
		Area:      userInfo.Area,
		AreaPath:  userInfo.AreaPath,
	}
	if err := h.db.Create(&class).Error; err != nil {
		c.JSON(http.StatusInternalServerError, response.InternalServerError("新增失败"))
		c.Abort()
		return
	}
	c.JSON(http.StatusOK, response.Success(dto.ToClassResponse(class)))
}

func (h *ClassHandler) RemoveClass(c *gin.Context) {
	id := c.Query("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, response.BadRequest("id not found"))
		c.Abort()
		return
	}
	class := models.Class{}
	if err := h.db.Where("id = ?", id).First(&class).Error; err != nil {
		c.JSON(http.StatusInternalServerError, response.InternalServerError("记录不存在"))
		c.Abort()
		return
	}
	if err := h.db.Unscoped().Delete(&class).Error; err != nil {
		c.JSON(http.StatusInternalServerError, response.InternalServerError("删除失败"))
		c.Abort()
		return
	}
	c.JSON(http.StatusOK, response.Success(true))
}

func (h *ClassHandler) UpdateClass(c *gin.Context) {
	var req dto.UpdateClassRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.BadRequest(err.Error()))
		c.Abort()
		return
	}
	var class models.Class
	if err := h.db.Where("id = ?", req.ID).First(&class).Error; err != nil {
		c.JSON(http.StatusInternalServerError, response.InternalServerError("记录存在"))
		return
	}
	updates := make(map[string]interface{})
	if req.ClassName != "" {
		updates["class_name"] = req.ClassName
	}
	if req.Xk != "" {
		updates["xk"] = req.Xk
	}
	if req.RoleType != "" {
		updates["role_type"] = req.RoleType
	}
	if len(updates) == 0 {
		c.JSON(http.StatusOK, response.Success(true))
		return
	}
	if err := h.db.Model(&class).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, response.InternalServerError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, response.Success(dto.ToClassResponse(class)))
}
