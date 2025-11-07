package db

import (
	"fmt"
	"go_project/internal/config"
	"go_project/internal/log"
	"time"

	"go_project/internal/models"

	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// 全局数据库实例
var DB *gorm.DB

func InitDB(cfg config.MysqlConfig) error {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.Username, cfg.Password, cfg.Host, cfg.Port, cfg.Database)

	// 使用我们自己的logger包
	log.Logger.Info("准备连接数据库",
		zap.String("database", cfg.Database),
		zap.String("host", cfg.Host),
		zap.Int("port", cfg.Port),
	)
	// 配置GORM日志（使用别名gormlogger）
	gormLog := newGormLogger()

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: gormLog, // 使用GORM的logger接口
	})

	if err != nil {
		log.Logger.Error("数据库连接失败", zap.Error(err))
		return err
	}

	// 配置连接池
	sqlDB, err := db.DB()
	if err != nil {
		log.Logger.Error("获取数据库连接池失败", zap.Error(err))
		return err
	}
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second)

	log.Logger.Info("数据库连接成功",
		zap.String("database", cfg.Database),
		zap.Int("max_idle_conns", cfg.MaxIdleConns),
		zap.Int("max_open_conns", cfg.MaxOpenConns),
	)
	db.AutoMigrate(&models.User{}, &models.Article{}, &models.Comment{})
	DB = db
	return nil
}

// 自定义GORM日志适配器
func newGormLogger() gormlogger.Interface {
	// 实现GORM日志与zap的适配
	return gormlogger.Default.LogMode(gormlogger.Info)
}
