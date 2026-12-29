package router

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"backend/config"
	"backend/handler"
	"backend/middleware"
	"backend/pkg/response"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// NewEngine 构建并配置 Gin 路由引擎
func NewEngine() *gin.Engine {
	cfg := config.Get()
	gin.SetMode(cfg.Server.Mode)

	r := gin.New()
	r.HandleMethodNotAllowed = true

	r.Use(
		middleware.RequestID(),
		middleware.Logger(zap.L(), cfg.Log.MaxBodyBytes),
		middleware.Recovery(zap.L(), true),
		middleware.CORS(),
	)

	r.NoRoute(func(c *gin.Context) {
		response.NotFound(c, "route not found")
	})
	r.NoMethod(func(c *gin.Context) {
		response.MethodNotAllowed(c, "method not allowed")
	})

	health := handler.NewHealthHandler()
	r.GET("/ping", health.Ping)
	r.GET("/healthz", health.Healthz)

	// 业务接口分组，按需在此挂载各模块路由
	api := r.Group("/api/" + cfg.Server.Version)
	{
		api.GET("/ping", health.Ping)
	}

	return r
}

// Run 启动 HTTP 服务并监听 ctx 取消信号执行优雅停机
func Run(ctx context.Context) error {
	cfg := config.Get()
	srv := &http.Server{
		Addr:              cfg.Server.Addr(),
		Handler:           NewEngine(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       cfg.Server.ReadTimeoutDuration(),
		WriteTimeout:      cfg.Server.WriteTimeoutDuration(),
	}

	errCh := make(chan error, 1)
	go func() {
		zap.L().Info("HTTP 服务启动",
			zap.String("addr", srv.Addr),
			zap.String("mode", cfg.Server.Mode),
			zap.String("version", cfg.Server.Version),
		)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return fmt.Errorf("HTTP 服务运行异常: %w", err)
	case <-ctx.Done():
		zap.L().Info("收到退出信号，开始优雅停机...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeoutDuration())
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("HTTP 服务优雅停机失败: %w", err)
		}
		zap.L().Info("HTTP 服务已安全退出")
		return nil
	}
}
