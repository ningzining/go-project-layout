package middleware

import (
	"alice/internal/pkg/response"
	"alice/internal/pkg/xerr"
	"alice/pkg/token"

	"fmt"

	"github.com/gin-gonic/gin"
)

const JwtPayloadKey = "jwtPayload"

func Authn(key string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.Request.Header.Get("Authorization")
		if len(header) == 0 {
			response.Error(c, xerr.ErrTokenInvalid)
			c.Abort()
			return
		}
		var tokenString string
		fmt.Sscanf(header, "Bearer %s", &tokenString)
		claims, err := token.Parse(tokenString, key)
		if err != nil {
			response.Error(c, xerr.ErrTokenInvalid)
			c.Abort()
			return
		}
		c.Set(JwtPayloadKey, claims)
		c.Next()
	}
}
