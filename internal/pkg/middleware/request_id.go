package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	XRequestId = "X-Request-ID"
)

func RequestId() gin.HandlerFunc {
	return RequestIdWithCustomKey(XRequestId)
}

// RequestIdWithCustomKey 自动增加requestId
func RequestIdWithCustomKey(trafficKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == http.MethodOptions {
			c.Next()
			return
		}
		requestId := c.GetHeader(trafficKey)
		if requestId == "" {
			requestId = c.GetHeader(strings.ToLower(trafficKey))
		}
		if requestId == "" {
			requestId = uuid.New().String()
		}
		// 将 RequestID 保存到 HTTP Header头中，供后续链路使用，Header 的键为 `X-Request-ID`
		c.Request.Header.Set(trafficKey, requestId)
		// 将 RequestID 保存到 context.Context 中，以便后续程序使用
		c.Set(trafficKey, requestId)
		// 将 RequestID 写入响应头
		c.Header(trafficKey, requestId)
		// 继续处理请求
		c.Next()
	}
}
