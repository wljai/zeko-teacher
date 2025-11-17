package middleware

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
	"zeko-teacher/internal/services"
	"zeko-teacher/pkg/response"
)

func JWTAuth(authClient *services.AuthClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, response.Unauthorized("无权限"))
			c.Abort()
			return
		}

		// 提取Bearer token
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, response.Unauthorized("Invalid authorization format"))
			c.Abort()
			return
		}

		tokenString := parts[1]
		userInfo, err := authClient.ValidateToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, response.Unauthorized("Invalid token"))
			c.Abort()
			return
		}
		err = authClient.CheckPermission(tokenString, c.Request.URL.Path, c.Request.Method)
		if err != nil {
			c.JSON(http.StatusForbidden, response.Unauthorized("无权限"))
			c.Abort()
			return
		}
		// 将用户信息存入上下文
		c.Set("user", userInfo)
		c.Next()
	}
}
