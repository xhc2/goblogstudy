package handlers

import (
	"go_project/internal/db"
	"go_project/internal/models"

	"net/http"

	"go_project/internal/log"

	"go_project/internal/auth"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

// {
//     "username": "John",
//     "email": "john@example.com",
//     "pwd":"11231",
//     "phone":"+8613666249238",
//     "postNum":610106
// }

func Login(c *gin.Context) {
	// var user models.User
	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		log.Logger.Error("Failed to login", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var storedUser models.User
	if err := db.DB.Where("username = ?", user.Username).First(&storedUser).Error; err != nil {
		log.Logger.Error("User not found", zap.Error(err))
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
		return
	}
	log.Logger.Info(" user ", zap.Any("user", storedUser))
	if err := bcrypt.CompareHashAndPassword([]byte(storedUser.Pwd), []byte(user.Pwd)); err != nil {
		log.Logger.Error("Invalid password", zap.Error(err))
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
		return
	}
	tokenString, err := auth.GenerateToken(&storedUser)
	if err != nil {
		log.Logger.Error("Failed to generate token", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": tokenString})

}

func Register(c *gin.Context) {
	// var user models.User
	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Pwd), bcrypt.DefaultCost)
	if err != nil {
		log.Logger.Error("Failed to hash password", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}
	user.Pwd = string(hashedPassword)
	if err := db.DB.Create(&user).Error; err != nil {
		log.Logger.Error("Failed to create user", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}
	// 保存用户到数据库
	c.JSON(200, gin.H{"message": "Register endpoint"})
}
