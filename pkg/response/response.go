package response

// Response 统一响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// PagedResponse 分页响应结构
type PagedResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Total   int64       `json:"total"`
	Page    int         `json:"page"`
	Size    int         `json:"size"`
}

// Success 成功响应
func Success(data interface{}) Response {
	return Response{
		Code:    200,
		Message: "success",
		Data:    data,
	}
}

// SuccessWithMessage 带消息的成功响应
func SuccessWithMessage(message string, data interface{}) Response {
	return Response{
		Code:    200,
		Message: message,
		Data:    data,
	}
}

// Error 错误响应
func Error(code int, message string) Response {
	return Response{
		Code:    code,
		Message: message,
	}
}

// BadRequest 400错误
func BadRequest(message string) Response {
	return Response{
		Code:    400,
		Message: message,
	}
}

// Unauthorized 401错误
func Unauthorized(message string) Response {
	return Response{
		Code:    401,
		Message: message,
	}
}

// Forbidden 403错误
func Forbidden(message string) Response {
	return Response{
		Code:    403,
		Message: message,
	}
}

// NotFound 404错误
func NotFound(message string) Response {
	return Response{
		Code:    404,
		Message: message,
	}
}

// InternalServerError 500错误
func InternalServerError(message string) Response {
	return Response{
		Code:    500,
		Message: message,
	}
}

// Paged 分页响应
func Paged(data interface{}, total int64, page, size int) PagedResponse {
	return PagedResponse{
		Code:    200,
		Message: "success",
		Data:    data,
		Total:   total,
		Page:    page,
		Size:    size,
	}
}
