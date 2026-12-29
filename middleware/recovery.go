package middleware

import (
	"errors"
	"net"
	"os"
	"runtime/debug"
	"strings"

	"backend/pkg/response"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Recovery 捕获请求处理链路中的 panic，记录日志并返回统一 JSON 错误响应
func Recovery(logger *zap.Logger, stack bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				if isBrokenPipe(rec) {
					logger.Error(c.Request.URL.Path,
						zap.Any("error", rec),
						zap.String("method", c.Request.Method),
						zap.String("request_id", c.GetString(ContextKeyRequestID)),
					)
					if err, ok := rec.(error); ok {
						_ = c.Error(err)
					}
					c.Abort()
					return
				}

				fields := []zap.Field{
					zap.Any("error", rec),
					zap.String("method", c.Request.Method),
					zap.String("path", c.Request.URL.Path),
					zap.String("query", c.Request.URL.RawQuery),
					zap.Any("headers", sanitizeHeaders(c.Request.Header)),
					zap.String("request_id", c.GetString(ContextKeyRequestID)),
				}
				if stack {
					fields = append(fields, zap.String("stack", string(debug.Stack())))
				}
				logger.Error("[Recovery from panic]", fields...)

				response.InternalError(c, "internal server error")
				c.Abort()
			}
		}()
		c.Next()
	}
}

func isBrokenPipe(rec any) bool {
	err, ok := rec.(error)
	if !ok {
		return false
	}
	var ne *net.OpError
	if !errors.As(err, &ne) {
		return false
	}
	var se *os.SyscallError
	if !errors.As(ne.Err, &se) {
		return false
	}
	msg := strings.ToLower(se.Error())
	return strings.Contains(msg, "broken pipe") || strings.Contains(msg, "connection reset by peer")
}
