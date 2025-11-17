package models

import (
	"gorm.io/gorm"
)

type Class struct {
	gorm.Model
	ClassName      string  `gorm:"not null;type:VARCHAR(255);"`
	RoleType       string  `gorm:"type:VARCHAR(255);"`
	Xk             string  `gorm:"type:VARCHAR(255);"`
	StudentNum     int     `gorm:"type:int4;"`
	AvgScore       float64 `gorm:"type:float4;"`
	ExcellenceRate float64 `gorm:"not null;type:float4;"`
	AttendanceRate float64 `gorm:"not null;type:float4;"`
	CreateBy       string  `gorm:"not null;type:VARCHAR(255);"`
	UpdateBy       string  `gorm:"not null;type:VARCHAR(255);"`
	Area           string  `gorm:"not null;type:VARCHAR(255);"`
	AreaPath       string  `gorm:"not null;type:VARCHAR(255);"`
}

func (Class) TableName() string {
	return "zeko_class"
}
