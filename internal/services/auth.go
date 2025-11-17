package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
	"zeko-teacher/internal/dto"
)

type AuthClient struct {
	baseURL    string
	httpClient *http.Client
}

type UserResponse struct {
	ID       string `json:"id"`
	UserName string `json:"username"`
	Password string `json:"password"`
	NickName string `json:"nick_name"`
	Phone    string `json:"phone"`
	Avatar   string `json:"avatar"`
	Sex      string `json:"sex"`
	Area     string `json:"area"`
	AreaPath string `json:"area_path"`
	//DeptId     int            `json:"dept_id"`
	Email      string         `json:"email"`
	Status     string         `json:"status"`
	CreateBy   string         `json:"create_by"`
	UpdateBy   string         `json:"update_by"`
	Remark     string         `json:"remark"`
	CreatedAt  string         `json:"created_at"`
	UpdatedAt  string         `json:"updated_at"`
	DeletedAt  string         `json:"deleted_at"`
	Identity   string         `json:"identity"`
	SuperAdmin int            `json:"super_admin"`
	Roles      []RoleResponse `json:"roles"`
	//Dept       DeptResponse   `json:"dept"`
}

type RoleResponse struct {
	ID       uint   `json:"id"`
	RoleName string `json:"role_name"`
	RoleKey  string `json:"role_key"`
}

type DeptResponse struct {
	ID       uint   `json:"id"`
	ParentID int    `json:"parent_id"`
	DeptName string `json:"dept_name"`
	DeptPath string `json:"dept_path"`
	Leader   int    `json:"leader"`
	Status   int    `json:"status"`
}
type LoginResponse struct {
	token   string
	expires string
	user    *UserResponse
}

func NewAuthClient(baseURL string) *AuthClient {
	return &AuthClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *AuthClient) ValidateToken(token string) (*UserResponse, error) {
	req, err := http.NewRequest("GET", c.baseURL+"/zeko-cas/api/user/profile", nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("auth service returned status: %d", resp.StatusCode)
	}
	var userResponse struct {
		Code    int          `json:"code"`
		Message string       `json:"message"`
		User    UserResponse `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&userResponse); err != nil {
		return nil, err
	}

	return &userResponse.User, nil
}

func (c *AuthClient) CheckPermission(token, path, method string) error {

	req, err := http.NewRequest("GET", c.baseURL+"/zeko-cas/api/permission/check?path="+path+"&method="+method, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("auth service returned status: %d", resp.StatusCode)
	}
	return nil
}

func (c *AuthClient) QueryMenu(token, applicationName string) ([]*dto.MenuResponse, error) {
	req, err := http.NewRequest("GET", c.baseURL+"/zeko-cas/api/menu/tree?application_name="+applicationName, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("auth service returned status: %d", resp.StatusCode)
	}
	var menuResponse struct {
		Code    int                 `json:"code"`
		Message string              `json:"message"`
		Data    []*dto.MenuResponse `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&menuResponse); err != nil {
		return nil, err
	}

	return menuResponse.Data, nil
}
