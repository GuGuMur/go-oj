package routes

import (
	"backend/server/config"
	"backend/server/handlers"
	"backend/server/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Register(db *gorm.DB, cfg config.Config) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(gin.Logger())

	corsConfig := cors.DefaultConfig()
	if len(cfg.CorsAllowOrigins) > 0 {
		corsConfig.AllowOrigins = cfg.CorsAllowOrigins
	}
	corsConfig.AllowCredentials = true
	corsConfig.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	router.Use(cors.New(corsConfig))

	h := handlers.NewHandler(db, cfg)

	// JWT认证中间件
	jwtAuth := middleware.AuthMiddleware(cfg, db)
	// 管理员权限检查中间件
	adminAuth := middleware.AdminRequired()

	api := router.Group("/api")
	{
		api.GET("/", h.HelloWorld)
		user := api.Group("/user")
		{
			user.POST("/register", h.UserRegister)
			user.POST("/login", h.UserLogin)
			user.POST("/logout", jwtAuth, h.UserLogout)
			user.GET("/get/login", jwtAuth, h.UserGetLogin)
			user.POST("/update/my", jwtAuth, h.UserUpdateMy)
			user.POST("/add", jwtAuth, adminAuth, h.UserAdd)
			user.POST("/delete", jwtAuth, adminAuth, h.UserDelete)
			user.POST("/update", jwtAuth, adminAuth, h.UserUpdate)
			user.GET("/get", jwtAuth, adminAuth, h.UserGetByID)
			user.GET("/get/vo", jwtAuth, h.UserGetVOByID)
			user.POST("/list/page", jwtAuth, adminAuth, h.UserListPage)
			user.POST("/list/page/vo", jwtAuth, h.UserListPageVO)
		}

		question := api.Group("/question")
		{
			question.POST("/add", jwtAuth, h.QuestionAdd)
			question.POST("/delete", jwtAuth, h.QuestionDelete)
			question.POST("/update", jwtAuth, adminAuth, h.QuestionUpdate)
			question.POST("/edit", jwtAuth, h.QuestionEdit)
			question.GET("/get", jwtAuth, h.QuestionGet)
			question.GET("/get/vo", h.QuestionGetVO)
			question.POST("/list/page/vo", h.QuestionListPageVO)
			question.POST("/my/list/page/vo", jwtAuth, h.QuestionListMyPageVO)
			question.POST("/list/page", jwtAuth, adminAuth, h.QuestionListPage)
			question.POST("/submit/do", jwtAuth, h.QuestionSubmitDo)
			question.POST("/submit/list/page", jwtAuth, h.QuestionSubmitListPage)
			question.GET("/submit/get", jwtAuth, h.QuestionSubmitGet)
			question.GET("/submit/supported-languages", h.SupportedLanguages)
		}
	}

	return router
}
