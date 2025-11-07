package handlers

import (
	"go_project/internal/db"
	"go_project/internal/log"
	"go_project/internal/models"
	"strconv" // 重新添加

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// 添加文章，删除文章，更新文章，查询文章，文章翻页
func AddArticleRoutes(c *gin.Context) {

	var aritcle models.Article
	if err := c.ShouldBindJSON(&aritcle); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	// 从 JWT 中间件设置的上下文中获取 userID
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(401, gin.H{"error": "无法获取用户信息"})
		return
	}
	aritcle.UserID = userID.(uint)
	log.Logger.Info(" article ", zap.Any("article", aritcle))

	if err := db.DB.Create(&aritcle).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to create article"})
		return
	}
	c.JSON(200, gin.H{"message": "Article added successfully", "article": aritcle})

}

func ModifyArticleRoutes(c *gin.Context) {
	var article models.Article
	if err := c.ShouldBindJSON(&article); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	// 从 JWT 中间件设置的上下文中获取 userID
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(401, gin.H{"error": "无法获取用户信息"})
		return
	}
	article.UserID = userID.(uint)
	if article.ID <= 0 {
		c.JSON(400, gin.H{"error": "Invalid article ID"})
		return
	}
	// 先检查文章是否存在，并且属于当前用户（安全验证）
	var existingArticle models.Article
	if err := db.DB.Where("id = ? AND user_id = ?", article.ID, userID.(uint)).First(&existingArticle).Error; err != nil {
		c.JSON(404, gin.H{"error": "Article not found or you don't have permission"})
		return
	}
	// 使用 Updates 更新指定字段（只更新非零值字段）
	result := db.DB.Model(&existingArticle).Updates(map[string]interface{}{
		"title":   article.Title,
		"content": article.Content,
	})
	if result.Error != nil {
		log.Logger.Error("Failed to update article", zap.Error(result.Error))
		c.JSON(500, gin.H{"error": "Failed to update article"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(400, gin.H{"error": "No changes made"})
		return
	}
	// 重新查询更新后的文章
	db.DB.First(&existingArticle, article.ID)
	c.JSON(200, gin.H{"message": "Article updated successfully", "article": existingArticle})
}

func GetArticles(c *gin.Context) {
	//分页查询文章列表
	// 从 JWT 中间件设置的上下文中获取 userID
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(401, gin.H{"error": "无法获取用户信息"})
		return
	}
	// 从查询参数获取分页参数（更符合 RESTful 规范）
	startIndexStr := c.GetHeader("start")  // 默认值为 "0"
	pageSizeStr := c.GetHeader("pageSize") // 默认每页 10 条
	log.Logger.Info("startIndexStr ", zap.Any("startIndexStr", startIndexStr), zap.Any("pageSizeStr", pageSizeStr))
	startIndex, err := strconv.Atoi(startIndexStr)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid start index"})
		return
	}
	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil {
		log.Logger.Error("startIndexStr ", zap.Error(err))
		c.JSON(400, gin.H{"error": "Invalid page size"})
		return
	}
	var articles []models.Article
	if err := db.DB.Where("user_id = ?", userID.(uint)).
		Preload("Comments", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC") // 可选：评论按时间排序
		}).
		Limit(pageSize).
		Offset(startIndex).
		Find(&articles).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to get articles"})
		return
	}
	c.JSON(200, gin.H{"articles": articles})
}

func AddCommentRoutes(c *gin.Context) {
	var comment models.Comment
	if err := c.ShouldBindJSON(&comment); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	// 从 JWT 中间件设置的上下文中获取 userID
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(401, gin.H{"error": "无法获取用户信息"})
		return
	}
	comment.UserID = userID.(uint)
	log.Logger.Info(" comment ", zap.Any("comment", comment))

	if err := db.DB.Create(&comment).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to create comment"})
		return
	}
	c.JSON(200, gin.H{"message": "Comment added successfully", "comment": comment})
}
