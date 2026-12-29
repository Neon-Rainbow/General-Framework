package handler

import (
	"time"

	"backend/config"
	"backend/pkg/response"

	"github.com/gin-gonic/gin"
)

// HealthHandler 系统探针与基础状态接口
type HealthHandler struct {
	startTime time.Time
}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{startTime: time.Now()}
}

// Ping 轻量连通性检查
func (h *HealthHandler) Ping(c *gin.Context) {
	response.OK(c, gin.H{
		"message": "pong",
	})
}

// Healthz 服务健康状态检查
func (h *HealthHandler) Healthz(c *gin.Context) {
	response.OK(c, gin.H{
		"status":  "ok",
		"version": config.Get().Server.Version,
		"uptime":  time.Since(h.startTime).Truncate(time.Second).String(),
	})
}
