package middleware

import (
	"alice/internal/pkg/response"
	"alice/internal/pkg/xerr"
	"alice/pkg/token"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

const JwtPayloadKey = "jwtPayload"

func Authn(key string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.Request.Header.Get("Authorization")
		tokenString, ok := strings.CutPrefix(header, "Bearer ")
		if !ok || tokenString == "" {
			response.Error(c, xerr.ErrTokenInvalid)
			c.Abort()
			return
		}
		claims, err := token.Parse(tokenString, key)
		if err != nil {
			response.Error(c, xerr.ErrTokenInvalid)
			c.Abort()
			return
		}
		c.Set(JwtPayloadKey, claims)
		c.Set(XUserIDKey, strconv.FormatUint(uint64(claims.ID), 10))
		c.Next()
	}
}
