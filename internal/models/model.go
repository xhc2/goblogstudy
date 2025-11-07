package models

import (
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	//30 的varchar类型，唯一，用username来做序列化，接收或者返回，required是必填，max是最大长度
	Username string `gorm:"type:varchar(30);not null;unique"  json:"username" form:"username" binding:"required,max=30"`
	Pwd      string `gorm:"type:varchar(100);not null" json:"pwd" form:"pwd" binding:"required,max=30"`
	//20 的varchar类型，唯一，用phone来做序列化，接收或者返回，required是必填，e164是国际电话号码格式，max是最大长度
	Phone string `gorm:"type:varchar(20);not null;unique" json:"phone" form:"phone" binding:"required,e164,max=20"`
	//30 的varchar类型，唯一，用email来做序列化，接收或者返回，omitempty是可选，email是邮箱格式，max是最大长度
	Email *string `gorm:"type:varchar(30);unique" json:"email" form:"email" binding:"omitempty,email,max=30"`
	//0 的int类型，默认值是0，用postNum来做序列化，接收或者返回，omitempty是可选，number是数字
	PostNum  int       `gorm:"default:0" json:"postNum" form:"postNum" binding:"omitempty,number"`
	Aritcle  []Article `gorm:"foreignKey:UserID" json:"articles" binding:"omitempty"`
	Comments []Comment `gorm:"foreignKey:UserID" json:"comments"  binding:"omitempty"`
}

type Article struct {
	gorm.Model
	Title    string    `gorm:"type:varchar(100);not null" json:"title" form:"title" binding:"required,max=100"`
	Content  string    `gorm:"type:text;not null" json:"content" form:"content" binding:"required"`
	UserID   uint      `gorm:"not null" json:"user_id" form:"user_id" binding:"omitempty"`
	Comments []Comment `gorm:"foreignKey:ArticleID" json:"comments" binding:"omitempty"`
}

type Comment struct {
	gorm.Model
	Content   string `gorm:"type:text;not null" json:"content" form:"content" binding:"required"`
	UserID    uint   `gorm:"not null" json:"user_id" form:"user_id" binding:"required"`
	ArticleID uint   `gorm:"not null" json:"Article_id" form:"aritcle_id" binding:"required"`
}

type UserRequest struct {
	Name  string `json:"name" binding:"required,min=2"`
	Email string `json:"email" binding:"required,email"`
}

// Claims JWT声明结构体
type Claims struct {
	UserID   uint   `json:"userID"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}
