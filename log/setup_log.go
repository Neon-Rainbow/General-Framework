package log

import (
	"backend/config"

	"go.uber.org/zap"
)

// Setup 初始化全局 zap 日志器，返回应在进程退出时调用的清理函数（刷盘并关闭文件句柄）
func Setup(cfg *config.Log) (func(), error) {
	logger, logFile, err := newLogger(cfg)
	if err != nil {
		return nil, err
	}
	zap.ReplaceGlobals(logger)

	cleanup := func() {
		_ = logger.Sync()
		if logFile != nil {
			_ = logFile.Close()
		}
	}
	return cleanup, nil
}

// MustSetup 初始化全局日志器，失败时 panic
func MustSetup(cfg *config.Log) func() {
	cleanup, err := Setup(cfg)
	if err != nil {
		panic(err)
	}
	return cleanup
}
