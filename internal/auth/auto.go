package auth

import (
	"errors"
	"go_project/internal/models"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var jwtKey = []byte("adjhgfeouwiemvcgdhjhlahujsnjfhdhusjhfdkjjdgjhhhikjm")

func GenerateToken(storedUser *models.User) (string, error) {
	// 设置令牌过期时间为当前时间加上30分钟
	expirationTime := time.Now().Add(30 * time.Minute)
	// 创建包含用户名和标准JWT声明的声明对象
	claims := &models.Claims{
		UserID:   storedUser.ID,
		Username: storedUser.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime), // 过期时间
			IssuedAt:  jwt.NewNumericDate(time.Now()),     // 签发时间
			Issuer:    "test",                             // 签发者
		},
	}
	// 使用HS256算法创建新的JWT令牌，并返回签名后的字符串形式
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtKey)
}

func ValidateToken(tokenString string) (*models.Claims, error) {
	// 解析令牌
	token, err := jwt.ParseWithClaims(tokenString, &models.Claims{}, func(token *jwt.Token) (interface{}, error) {
		return jwtKey, nil
	})

	if err != nil {
		return nil, err
	}

	// 验证令牌并提取声明
	if claims, ok := token.Claims.(*models.Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("无效的JWT令牌")
}

func JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从Authorization头获取令牌
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(401, gin.H{"error": "请求头中缺少Authorization"})
			c.Abort()
			return
		}

		// 检查令牌格式（Bearer <token>）
		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			c.JSON(401, gin.H{"error": "Authorization格式错误"})
			c.Abort()
			return
		}

		// 验证令牌
		claims, err := ValidateToken(parts[1])
		if err != nil {
			c.JSON(401, gin.H{"error": "无效的或已过期的令牌"})
			c.Abort()
			return
		}

		// 将用户ID和用户名存入上下文
		c.Set("userID", claims.UserID)
		c.Set("username", claims.Username)

		c.Next()
	}
}
