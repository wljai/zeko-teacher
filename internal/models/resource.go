package models

import "gorm.io/gorm"

type Resource struct {
	gorm.Model
	Title    string `gorm:"not null;type:VARCHAR(255);"`
	Xk       string `gorm:"type:VARCHAR(255);"`
	Grade    string `gorm:"not null;type:VARCHAR(255);"`
	Type     string `gorm:"not null;type:VARCHAR(50);"`
	Source   string `gorm:"not null;type:VARCHAR(50);"`
	Content  string `gorm:"type:text;"`
	FileUrl  string `gorm:"type:VARCHAR(255);"`
	CreateBy string `gorm:"not null;type:VARCHAR(255);"`
	UpdateBy string `gorm:"not null;type:VARCHAR(255);"`
	Area     string `gorm:"not null;type:VARCHAR(255);"`
	AreaPath string `gorm:"not null;type:VARCHAR(255);"`
}

func (Resource) TableName() string {
	return "zeko_resource"
}
