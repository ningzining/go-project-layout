package middleware

import (
	"fmt"
	"log/slog"
	"runtime/debug"

	"alice/internal/pkg/response"
	"alice/internal/pkg/xerr"

	"github.com/gin-gonic/gin"
)

// Recovery 捕获 panic，通过 slog 记录 panic 信息与堆栈，并返回统一错误响应.
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				slog.Error("panic recovered",
					"error", fmt.Sprint(err),
					"method", c.Request.Method,
					"path", c.Request.URL.Path,
					"client_ip", c.ClientIP(),
					"stack", string(debug.Stack()),
				)
				if c.Writer.Written() {
					c.Abort()
					return
				}
				response.Error(c, xerr.InternalServerError)
				c.Abort()
			}
		}()
		c.Next()
	}
}
