package dto

type MenuResponse struct {
	ID        uint            `json:"id"`
	CreatedAt string          `json:"created_at"`
	UpdatedAt string          `json:"updated_at"`
	DeletedAt string          `json:"deleted_at"`
	MenuName  string          `json:"menuName"`
	Title     string          `json:"title"`
	Path      string          `json:"path"`
	Method    string          `json:"method"`
	Icon      string          `json:"icon"`
	MenuType  string          `json:"menuType"`
	ParentId  uint            `json:"parentId"`
	Sort      int             `json:"sort"`
	Visible   string          `json:"visible"`
	Children  []*MenuResponse `json:"children"`
}
