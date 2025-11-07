package routes

import (
	"go_project/internal/auth"
	"go_project/internal/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	r.POST("/login", handlers.Login)
	r.POST("/register", handlers.Register)

	pro := r.Group("/")
	pro.Use(auth.JWTAuthMiddleware())
	{
		pro.POST("/addArticle", handlers.AddArticleRoutes)
		pro.POST("/updateArticle", handlers.ModifyArticleRoutes)
		pro.GET("/getArticles", handlers.GetArticles)
		pro.POST("/addComment", handlers.AddCommentRoutes)

	}

}
