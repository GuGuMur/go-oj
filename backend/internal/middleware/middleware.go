package middleware

import (
	"backend/internal/models"
	"backend/internal/utils"

	"github.com/gin-gonic/gin"
)

const userContextKey = "loginUser"

// GetLoginUser 从context中获取已登录用户
func GetLoginUser(c *gin.Context) models.User {
	if val, ok := c.Get(userContextKey); ok {
		if user, ok := val.(models.User); ok {
			return user
		}
	}
	return models.User{}
}

// AdminRequired 管理员权限中间件
func AdminRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := GetLoginUser(c)
		if user.ID == 0 || user.UserRole != "admin" {
			status, payload := utils.Error("无权限", utils.CodeForbidden)
			c.JSON(status, payload)
			c.Abort()
			return
		}
		c.Next()
	}
}
