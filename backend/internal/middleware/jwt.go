package middleware

import (
	"backend/internal/config"
	"backend/internal/models"
	"backend/internal/utils"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"gorm.io/gorm"
)

// CustomClaims 自定义JWT声明
type CustomClaims struct {
	ID       uint   `json:"id"`
	Account  string `json:"account"`
	Role     string `json:"role"`
	UserName string `json:"userName"`
	jwt.RegisteredClaims
}

// GenerateToken 生成JWT token
func GenerateToken(user models.User, secret string, expireDuration time.Duration) (string, error) {
	expirationTime := time.Now().Add(expireDuration)
	claims := CustomClaims{
		ID:       user.ID,
		Account:  user.UserAccount,
		Role:     user.UserRole,
		UserName: user.UserName,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "go-oj",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", err
	}
	return tokenString, nil
}

// VerifyToken 验证JWT token
func VerifyToken(tokenString, secret string) (*CustomClaims, error) {
	claims := &CustomClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, jwt.ErrSignatureInvalid
	}

	return claims, nil
}

// AuthMiddleware JWT认证中间件
func AuthMiddleware(cfg config.Config, db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从header中获取token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			status, payload := utils.Error("未登录", utils.CodeNoAuth)
			c.JSON(status, payload)
			c.Abort()
			return
		}

		// 检查Bearer前缀
		const bearerSchema = "Bearer "
		if len(authHeader) > len(bearerSchema) && authHeader[:len(bearerSchema)] == bearerSchema {
			authHeader = authHeader[len(bearerSchema):]
		}

		// 验证token
		claims, err := VerifyToken(authHeader, cfg.JWTSecret)
		if err != nil {
			status, payload := utils.Error("登录已过期", utils.CodeNoAuth)
			c.JSON(status, payload)
			c.Abort()
			return
		}

		// 从数据库获取用户信息
		var user models.User
		if err := db.First(&user, claims.ID).Error; err != nil {
			status, payload := utils.Error("用户不存在", utils.CodeNoAuth)
			c.JSON(status, payload)
			c.Abort()
			return
		}

		c.Set(userContextKey, user)
		c.Next()
	}
}
