package log

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"backend/config"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// newLogger 创建并初始化 zap 日志实例，同时返回待关闭的日志文件句柄（可为 nil）
func newLogger(cfg *config.Log) (*zap.Logger, *os.File, error) {
	level := parseLevel(cfg.Level)

	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.TimeKey = "time"
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	syncers := []zapcore.WriteSyncer{zapcore.AddSync(os.Stdout)}
	var logFile *os.File

	if strings.TrimSpace(cfg.FilePath) != "" {
		projectDir, err := os.Getwd()
		if err != nil {
			return nil, nil, fmt.Errorf("无法获取当前工作目录: %w", err)
		}
		filePath, err := resolvePathInDir(projectDir, cfg.FilePath)
		if err != nil {
			return nil, nil, err
		}
		if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
			return nil, nil, fmt.Errorf("创建日志目录失败: %w", err)
		}
		logFile, err = os.OpenFile(filePath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			return nil, nil, fmt.Errorf("打开日志文件失败: %w", err)
		}
		syncers = append(syncers, zapcore.AddSync(logFile))
	}

	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderConfig),
		zapcore.NewMultiWriteSyncer(syncers...),
		level,
	)

	logger := zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
	return logger, logFile, nil
}

// parseLevel 解析日志级别，支持字符串名称与历史数字值（-1~5）
func parseLevel(raw string) zapcore.Level {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "debug", "-1":
		return zapcore.DebugLevel
	case "info", "0":
		return zapcore.InfoLevel
	case "warn", "warning", "1":
		return zapcore.WarnLevel
	case "error", "2":
		return zapcore.ErrorLevel
	case "dpanic", "3":
		return zapcore.DPanicLevel
	case "panic", "4":
		return zapcore.PanicLevel
	case "fatal", "5":
		return zapcore.FatalLevel
	default:
		return zapcore.InfoLevel
	}
}

// resolvePathInDir 校验并解析位于基准目录内的文件路径，防止路径穿越与同前缀目录绕过
func resolvePathInDir(baseDir, target string) (string, error) {
	absBase, err := filepath.Abs(baseDir)
	if err != nil {
		return "", fmt.Errorf("解析基准目录失败: %w", err)
	}

	var candidate string
	if filepath.IsAbs(target) {
		candidate = filepath.Clean(target)
	} else {
		candidate = filepath.Join(absBase, target)
	}

	absTarget, err := filepath.Abs(candidate)
	if err != nil {
		return "", fmt.Errorf("解析目标路径失败: %w", err)
	}

	rel, err := filepath.Rel(absBase, absTarget)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("文件路径非法: %s 不在项目目录下", absTarget)
	}

	return absTarget, nil
}
