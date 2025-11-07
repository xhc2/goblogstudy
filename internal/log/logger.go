package log

import (
	"go_project/internal/config"
	"os"
	"path/filepath"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

// 全局日志实例
var Logger *zap.Logger

func InitLogger(cfg config.LogConfig) {
	// 创建日志目录
	if err := os.MkdirAll(filepath.Dir(cfg.OutputPath), 0755); err != nil {
		panic("创建日志目录失败: " + err.Error())
	}
	// 设置日志级别
	level := zap.NewAtomicLevel()
	switch cfg.Level {
	case "debug":
		level.SetLevel(zap.DebugLevel)
	case "warn":
		level.SetLevel(zap.WarnLevel)
	case "error":
		level.SetLevel(zap.ErrorLevel)
	default:
		level.SetLevel(zap.InfoLevel)
	}
	// 日志输出配置
	writeSyncer := getLogWriter(cfg)
	// 日志格式配置
	encoder := getEncoder(cfg.Format)
	// 核心配置
	core := zapcore.NewCore(encoder, writeSyncer, level)

	// 创建logger
	Logger = zap.New(core, zap.AddCaller())
}

func getLogWriter(cfg config.LogConfig) zapcore.WriteSyncer {
	// 日志轮转配置
	lumberJackLogger := &lumberjack.Logger{
		Filename:   cfg.OutputPath,
		MaxSize:    cfg.MaxSize,
		MaxAge:     cfg.MaxAge,
		MaxBackups: cfg.MaxBackups,
		Compress:   cfg.Compress,
	}
	// 如果需要同时输出到控制台
	if cfg.Console {
		return zapcore.NewMultiWriteSyncer(
			zapcore.AddSync(os.Stdout),
			zapcore.AddSync(lumberJackLogger),
		)
	}

	return zapcore.AddSync(lumberJackLogger)
}

// 获取日志编码器
func getEncoder(format string) zapcore.Encoder {
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	encoderConfig.EncodeCaller = zapcore.ShortCallerEncoder

	if format == "console" {
		return zapcore.NewConsoleEncoder(encoderConfig)
	}
	return zapcore.NewJSONEncoder(encoderConfig)
}
