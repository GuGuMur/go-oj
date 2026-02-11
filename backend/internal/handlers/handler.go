package handlers

import (
	"backend/internal/config"
	"backend/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct {
	db  *gorm.DB
	cfg config.Config
}

func NewHandler(db *gorm.DB, cfg config.Config) *Handler {
	return &Handler{db: db, cfg: cfg}
}

// HelloWorld 测试接口
// @Summary      运行检查
// @Description  检查服务器是否正常运行
// @Tags         health
// @Accept       json
// @Produce      json
// @Success      200  {object}  handlers.StringResponse
// @Router       /api [get]
func (h *Handler) HelloWorld(c *gin.Context) {
	status, payload := utils.Success("Run successfully!")
	c.JSON(status, payload)
}
