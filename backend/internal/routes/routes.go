package routes

import (
	"backend/internal/config"
	"backend/internal/handlers"
	"backend/internal/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Register(db *gorm.DB, cfg config.Config) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(gin.Logger())
	router.Use(cors.Default())

	h := handlers.NewHandler(db, cfg)

	api := router.Group("/api")
	{
		api.GET("/", h.HelloWorld)
		user := api.Group("/user")
		{
			user.POST("/register", h.UserRegister)
			user.POST("/login", h.UserLogin)
			user.POST("/logout", middleware.AuthRequired(db, cfg.TokenHeader), h.UserLogout)
			user.GET("/get/login", middleware.AuthRequired(db, cfg.TokenHeader), h.UserGetLogin)
			user.POST("/update/my", middleware.AuthRequired(db, cfg.TokenHeader), h.UserUpdateMy)
			user.POST("/add", middleware.AuthRequired(db, cfg.TokenHeader), middleware.AdminRequired(), h.UserAdd)
			user.POST("/delete", middleware.AuthRequired(db, cfg.TokenHeader), middleware.AdminRequired(), h.UserDelete)
			user.POST("/update", middleware.AuthRequired(db, cfg.TokenHeader), middleware.AdminRequired(), h.UserUpdate)
			user.GET("/get", middleware.AuthRequired(db, cfg.TokenHeader), middleware.AdminRequired(), h.UserGetByID)
			user.GET("/get/vo", middleware.AuthRequired(db, cfg.TokenHeader), h.UserGetVOByID)
			user.POST("/list/page", middleware.AuthRequired(db, cfg.TokenHeader), middleware.AdminRequired(), h.UserListPage)
			user.POST("/list/page/vo", middleware.AuthRequired(db, cfg.TokenHeader), h.UserListPageVO)
		}

		post := api.Group("/post")
		{
			post.POST("/add", middleware.AuthRequired(db, cfg.TokenHeader), h.PostAdd)
			post.POST("/delete", middleware.AuthRequired(db, cfg.TokenHeader), h.PostDelete)
			post.POST("/update", middleware.AuthRequired(db, cfg.TokenHeader), middleware.AdminRequired(), h.PostUpdate)
			post.POST("/edit", middleware.AuthRequired(db, cfg.TokenHeader), h.PostEdit)
			post.GET("/get/vo", h.PostGetVO)
			post.POST("/list/page/vo", h.PostListPageVO)
			post.POST("/my/list/page/vo", middleware.AuthRequired(db, cfg.TokenHeader), h.PostListMyPageVO)
			post.POST("/search/page/vo", h.PostSearchPageVO)
		}

		postThumb := api.Group("/post_thumb")
		{
			postThumb.POST("/", middleware.AuthRequired(db, cfg.TokenHeader), h.PostThumbToggle)
		}

		postFavour := api.Group("/post_favour")
		{
			postFavour.POST("/", middleware.AuthRequired(db, cfg.TokenHeader), h.PostFavourToggle)
			postFavour.POST("/my/list/page", middleware.AuthRequired(db, cfg.TokenHeader), h.PostFavourListMy)
			postFavour.POST("/list/page", middleware.AuthRequired(db, cfg.TokenHeader), h.PostFavourListByUser)
		}

		question := api.Group("/question")
		{
			question.POST("/add", middleware.AuthRequired(db, cfg.TokenHeader), h.QuestionAdd)
			question.POST("/delete", middleware.AuthRequired(db, cfg.TokenHeader), h.QuestionDelete)
			question.POST("/update", middleware.AuthRequired(db, cfg.TokenHeader), middleware.AdminRequired(), h.QuestionUpdate)
			question.POST("/edit", middleware.AuthRequired(db, cfg.TokenHeader), h.QuestionEdit)
			question.GET("/get", middleware.AuthRequired(db, cfg.TokenHeader), h.QuestionGet)
			question.GET("/get/vo", h.QuestionGetVO)
			question.POST("/list/page/vo", h.QuestionListPageVO)
			question.POST("/my/list/page/vo", middleware.AuthRequired(db, cfg.TokenHeader), h.QuestionListMyPageVO)
			question.POST("/list/page", middleware.AuthRequired(db, cfg.TokenHeader), middleware.AdminRequired(), h.QuestionListPage)
			question.POST("/question_submit/do", middleware.AuthRequired(db, cfg.TokenHeader), h.QuestionSubmitDo)
			question.POST("/question_submit/list/page", middleware.AuthRequired(db, cfg.TokenHeader), h.QuestionSubmitListPage)
		}
	}

	return router
}
