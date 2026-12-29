package middleware

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

var sensitiveHeaders = map[string]struct{}{
	"authorization":       {},
	"proxy-authorization": {},
	"cookie":              {},
	"set-cookie":          {},
	"x-api-key":           {},
	"x-auth-token":        {},
}

type restoredBody struct {
	io.Reader
	io.Closer
}

// Logger 记录 HTTP 请求的结构化日志，对请求体做长度限制并对敏感请求头脱敏
func Logger(logger *zap.Logger, maxBodyBytes int) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		bodySnippet := peekRequestBody(c.Request, maxBodyBytes)

		c.Next()

		cost := time.Since(start)
		c.Set("cost", cost)

		logger.Info(path,
			zap.Int("status", c.Writer.Status()),
			zap.String("method", c.Request.Method),
			zap.Any("headers", sanitizeHeaders(c.Request.Header)),
			zap.String("path", path),
			zap.String("query", query),
			zap.String("body", bodySnippet),
			zap.String("ip", c.ClientIP()),
			zap.String("user_agent", c.Request.UserAgent()),
			zap.String("errors", c.Errors.ByType(gin.ErrorTypePrivate).String()),
			zap.Duration("cost", cost),
			zap.String("request_id", c.GetString(ContextKeyRequestID)),
		)
	}
}

// peekRequestBody 仅预览最多 maxBytes 字节的请求体，并无损还原原始 Body 流供后续 Handler 读取
func peekRequestBody(req *http.Request, maxBytes int) string {
	if maxBytes <= 0 || req.Body == nil || req.Body == http.NoBody {
		return ""
	}
	orig := req.Body
	buf, err := io.ReadAll(io.LimitReader(orig, int64(maxBytes)+1))
	req.Body = restoredBody{
		Reader: io.MultiReader(bytes.NewReader(buf), orig),
		Closer: orig,
	}
	if err != nil {
		return ""
	}
	if len(buf) > maxBytes {
		return string(buf[:maxBytes]) + "...(truncated)"
	}
	return string(buf)
}

func sanitizeHeaders(h http.Header) map[string]string {
	out := make(map[string]string, len(h))
	for k, vals := range h {
		if _, sensitive := sensitiveHeaders[strings.ToLower(k)]; sensitive {
			out[k] = "[REDACTED]"
			continue
		}
		out[k] = strings.Join(vals, ", ")
	}
	return out
}
