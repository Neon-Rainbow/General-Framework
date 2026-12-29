package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	CodeOK            = 0
	CodeBadRequest    = 40000
	CodeUnauthorized  = 40100
	CodeForbidden     = 40300
	CodeNotFound      = 40400
	CodeMethodAllowed = 40500
	CodeInternalError = 50000
)

// Body 统一 JSON 响应结构
type Body struct {
	Code      int    `json:"code"`
	Message   string `json:"message"`
	Data      any    `json:"data,omitempty"`
	RequestID string `json:"request_id,omitempty"`
}

func requestID(c *gin.Context) string {
	if id := c.GetString("request_id"); id != "" {
		return id
	}
	return c.Writer.Header().Get("X-Request-Id")
}

// OK 返回成功响应
func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Body{
		Code:      CodeOK,
		Message:   "ok",
		Data:      data,
		RequestID: requestID(c),
	})
}

// Fail 返回指定 HTTP 状态码与业务错误码的失败响应
func Fail(c *gin.Context, httpStatus, code int, message string) {
	c.JSON(httpStatus, Body{
		Code:      code,
		Message:   message,
		RequestID: requestID(c),
	})
}

// BadRequest 400 参数错误
func BadRequest(c *gin.Context, message string) {
	Fail(c, http.StatusBadRequest, CodeBadRequest, message)
}

// NotFound 404 资源或路由不存在
func NotFound(c *gin.Context, message string) {
	Fail(c, http.StatusNotFound, CodeNotFound, message)
}

// MethodNotAllowed 405 请求方法不允许
func MethodNotAllowed(c *gin.Context, message string) {
	Fail(c, http.StatusMethodNotAllowed, CodeMethodAllowed, message)
}

// InternalError 500 服务内部错误
func InternalError(c *gin.Context, message string) {
	Fail(c, http.StatusInternalServerError, CodeInternalError, message)
}
