package middleware

import (
	"strings"

	"backend/internal/models"
	"backend/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const userContextKey = "loginUser"

func AuthRequired(db *gorm.DB, tokenHeader string) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractToken(c, tokenHeader)
		if token == "" {
			status, payload := utils.Error("未登录", utils.CodeNoAuth)
			c.JSON(status, payload)
			c.Abort()
			return
		}
		var user models.User
		if err := db.Where("token = ?", token).First(&user).Error; err != nil {
			status, payload := utils.Error("登录已过期", utils.CodeNoAuth)
			c.JSON(status, payload)
			c.Abort()
			return
		}
		c.Set(userContextKey, user)
		c.Next()
	}
}

func extractToken(c *gin.Context, tokenHeader string) string {
	token := strings.TrimSpace(c.GetHeader(tokenHeader))
	if token == "" {
		return ""
	}
	if strings.EqualFold(tokenHeader, "Authorization") {
		const bearerPrefix = "Bearer "
		if len(token) >= len(bearerPrefix) && strings.EqualFold(token[:len(bearerPrefix)], bearerPrefix) {
			token = token[len(bearerPrefix):]
		}
	}
	return strings.TrimSpace(token)
}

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

func GetLoginUser(c *gin.Context) models.User {
	if val, ok := c.Get(userContextKey); ok {
		if user, ok := val.(models.User); ok {
			return user
		}
	}
	return models.User{}
}
