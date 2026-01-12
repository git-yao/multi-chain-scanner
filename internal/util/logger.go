package util

import (
	"multi-chain-scanner/config"
	"os"
	"path/filepath"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

var Logger *zap.Logger

func InitLogger() error {
	cfg := config.GlobalConfig.Logger
	// 创建日志目录
	if err := os.MkdirAll(cfg.Path, 0755); err != nil {
		return err
	}

	// 日志切割配置
	lumberjackLogger := &lumberjack.Logger{
		Filename:   filepath.Join(cfg.Path, "scanner.log"),
		MaxSize:    100, // 单个文件最大100MB
		MaxBackups: 10,  // 最多保留10个备份
		MaxAge:     7,   // 保留7天
		Compress:   true,
	}

	// 设置日志级别
	level := zapcore.InfoLevel
	switch cfg.Level {
	case "debug":
		level = zapcore.DebugLevel
	case "warn":
		level = zapcore.WarnLevel
	case "error":
		level = zapcore.ErrorLevel
	}

	// 构建编码器配置
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = func(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
		enc.AppendString(t.Format("2006-01-02 15:04:05"))
	}
	encoderConfig.TimeKey = "time"
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder

	// 创建核心
	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderConfig),
		zapcore.AddSync(lumberjackLogger),
		level,
	)

	Logger = zap.New(core, zap.AddCaller())
	return nil
}
