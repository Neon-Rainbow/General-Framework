package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"backend/config"
	"backend/log"
	"backend/logo"
	"backend/router"

	"go.uber.org/zap"
)

func main() {
	// 初始化配置（支持热更新）
	config.MustInit()

	// 初始化全局日志，退出时统一刷盘并关闭文件句柄
	cleanupLog := log.MustSetup(&config.Get().Log)
	defer cleanupLog()

	// 打印启动 Logo
	logo.Print()

	// 监听系统退出信号并启动 HTTP 服务
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := router.Run(ctx); err != nil {
		zap.L().Error("服务异常退出", zap.Error(err))
		cleanupLog()
		os.Exit(1)
	}
}
