package models

type Dict struct {
	ID         uint   `gorm:"primaryKey" json:"id"`
	DictType   string `gorm:"type:VARCHAR(255);" json:"dict_type"`
	DictName   string `gorm:"type:VARCHAR(255);" json:"dict_name"`
	DictCode   string `gorm:"type:VARCHAR(255);" json:"dict_code"`
	ParentCode string `gorm:"type:VARCHAR(255);" json:"parent_code"`
}

func (Dict) TableName() string {
	return "zeko_dict"
}
