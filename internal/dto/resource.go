package dto

import "zeko-teacher/internal/models"

type ResourcePageReq struct {
	PageBasic
	Title  string `form:"title"`
	Xk     string `form:"xk"`
	Grade  string `form:"grade"`
	Type   string `form:"type"`
	Source string `form:"source"`
}

type ResourceCreateReq struct {
	Title   string `json:"title" binding:"required"`
	Type    string `json:"type" binding:"required"`
	Xk      string `json:"xk" binding:"required"`
	Grade   string `json:"grade" binding:"required"`
	Source  string `json:"source" binding:"required"`
	Content string `json:"content"`
	FileUrl string `json:"fileUrl"`
}

type UpdateResourceRequest struct {
	ID      int64  `json:"id" binding:"required"`
	Title   string `json:"title"`
	Type    string `json:"type"`
	Xk      string `json:"xk"`
	Grade   string `json:"grade"`
	Source  string `json:"source"`
	Content string `json:"content"`
	FileUrl string `json:"fileUrl"`
}

type ResourceResponse struct {
	ID        uint   `json:"id"`
	Title     string `json:"title"`
	CreateBy  string `json:"createBy"`
	UpdateBy  string `json:"updateBy"`
	Type      string `json:"type"`
	Xk        string `json:"xk"`
	Grade     string `json:"grade"`
	CreatedAt string `json:"createdAt"`
	Source    string `json:"source"`
	UpdatedAt string `json:"updatedAt"`
	Content   string `json:"content"`
	FileUrl   string `json:"fileUrl"`
	DeletedAt string `json:"deletedAt"`
	Area      string `json:"area"`
	AreaPath  string `json:"areaPath"`
}

func ToResourceResponse(resource models.Resource) ResourceResponse {
	return ResourceResponse{
		ID:        resource.ID,
		Title:     resource.Title,
		CreateBy:  resource.CreateBy,
		UpdateBy:  resource.UpdateBy,
		Type:      resource.Type,
		CreatedAt: resource.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: resource.UpdatedAt.Format("2006-01-02 15:04:05"),
		DeletedAt: resource.DeletedAt.Time.Format("2006-01-02 15:04:05"),
		Area:      resource.Area,
		Xk:        resource.Xk,
		Grade:     resource.Grade,
		Source:    resource.Source,
		AreaPath:  resource.AreaPath,
		Content:   resource.Content,
		FileUrl:   resource.FileUrl,
	}
}
