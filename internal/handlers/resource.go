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

type ResourceHandler struct {
	config     *config.Config
	db         *gorm.DB
	authClient *services.AuthClient
}

func NewResourceHandler(cfg *config.Config, db *gorm.DB, client *services.AuthClient) *ResourceHandler {
	return &ResourceHandler{
		config:     cfg,
		db:         db,
		authClient: client,
	}
}

func (h *ResourceHandler) ResourceList(c *gin.Context) {
	var req dto.ResourcePageReq
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.BadRequest(err.Error()))
		c.Abort()
		return
	}
	query := h.db.Model(&models.Resource{})
	if req.Xk != "" {
		query = query.Where("xk = ?", req.Xk)
	}
	if req.Title != "" {
		query = query.Where("title like ?", "%"+req.Title+"%")
	}
	if req.Grade != "" {
		query = query.Where("grade = ?", req.Grade)
	}
	if req.Source != "" {
		query = query.Where("source = ?", req.Source)
	}
	if req.Type != "" {
		query = query.Where("type = ?", req.Type)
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
	var resources []models.Resource
	if err := query.Offset(offset).Limit(pageSize).Find(&resources).Error; err != nil {
		c.JSON(http.StatusInternalServerError, response.Unauthorized("查询失败"))
		c.Abort()
		return
	}
	var resourceResponses []dto.ResourceResponse
	for _, resource := range resources {
		resourceResponses = append(resourceResponses, dto.ToResourceResponse(resource))
	}
	c.JSON(http.StatusOK, response.PagedResponse{
		Code:    http.StatusOK,
		Message: "success",
		Data:    resourceResponses,
		Page:    page,
		Size:    pageSize,
		Total:   total,
	})
}

func (h *ResourceHandler) CreateResource(c *gin.Context) {
	var req dto.ResourceCreateReq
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

	resource := models.Resource{
		Title:    req.Title,
		Type:     req.Type,
		Xk:       req.Xk,
		Grade:    req.Grade,
		Source:   req.Source,
		Content:  req.Content,
		FileUrl:  req.FileUrl,
		CreateBy: userInfo.ID,
		Area:     userInfo.Area,
		AreaPath: userInfo.AreaPath,
	}
	if err := h.db.Create(&resource).Error; err != nil {
		c.JSON(http.StatusInternalServerError, response.InternalServerError("新增失败"))
		c.Abort()
		return
	}
	c.JSON(http.StatusOK, response.Success(dto.ToResourceResponse(resource)))
}

func (h *ResourceHandler) RemoveResource(c *gin.Context) {
	id := c.Query("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, response.BadRequest("id not found"))
		c.Abort()
		return
	}
	class := models.Resource{}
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

func (h *ResourceHandler) UpdateResource(c *gin.Context) {
	var req dto.UpdateResourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.BadRequest(err.Error()))
		c.Abort()
		return
	}
	var resource models.Resource
	if err := h.db.Where("id = ?", req.ID).First(&resource).Error; err != nil {
		c.JSON(http.StatusInternalServerError, response.InternalServerError("记录存在"))
		return
	}
	updates := make(map[string]interface{})
	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Xk != "" {
		updates["xk"] = req.Xk
	}
	if req.Grade != "" {
		updates["grade"] = req.Grade
	}
	if req.Source != "" {
		updates["source"] = req.Source
	}
	if req.Content != "" {
		updates["content"] = req.Content
	}
	if req.Type != "" {
		updates["type"] = req.Type
	}
	if req.FileUrl != "" {
		updates["file_url"] = req.FileUrl
	}
	if len(updates) == 0 {
		c.JSON(http.StatusOK, response.Success(true))
		return
	}
	if err := h.db.Model(&resource).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, response.InternalServerError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, response.Success(dto.ToResourceResponse(resource)))
}
