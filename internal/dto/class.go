package dto

import "zeko-teacher/internal/models"

type ClassPageReq struct {
	PageBasic
	ClassName string `form:"className"`
	Xk        string `form:"xk"`
}

type ClassCreateReq struct {
	ClassName string `json:"className" binding:"required"`
	RoleType  string `json:"roleType" binding:"required"`
	Xk        string `json:"xk" binding:"required"`
}

type UpdateClassRequest struct {
	ID        uint   `json:"id" binding:"required"`
	ClassName string `json:"className"`
	RoleType  string `json:"roleType"`
	Xk        string `json:"xk"`
}

type ClassResponse struct {
	ID             uint    `json:"id"`
	ClassName      string  `json:"className"`
	CreateBy       string  `json:"createBy"`
	UpdateBy       string  `json:"updateBy"`
	RoleType       string  `json:"roleType"`
	Xk             string  `json:"xk"`
	StudentNum     int     `json:"studentNum"`
	CreatedAt      string  `json:"createdAt"`
	AvgScore       float64 `json:"avgScore"`
	UpdatedAt      string  `json:"updatedAt"`
	ExcellenceRate float64 `json:"excellenceRate"`
	AttendanceRate float64 `json:"attendanceRate"`
	DeletedAt      string  `json:"deletedAt"`
	Area           string  `json:"area"`
	AreaPath       string  `json:"areaPath"`
}

func ToClassResponse(class models.Class) ClassResponse {
	return ClassResponse{
		ID:             class.ID,
		ClassName:      class.ClassName,
		CreateBy:       class.CreateBy,
		UpdateBy:       class.UpdateBy,
		RoleType:       class.RoleType,
		CreatedAt:      class.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:      class.UpdatedAt.Format("2006-01-02 15:04:05"),
		DeletedAt:      class.DeletedAt.Time.Format("2006-01-02 15:04:05"),
		Area:           class.Area,
		Xk:             class.Xk,
		AvgScore:       class.AvgScore,
		ExcellenceRate: class.ExcellenceRate,
		AreaPath:       class.AreaPath,
		StudentNum:     class.StudentNum,
		AttendanceRate: class.AttendanceRate,
	}
}
