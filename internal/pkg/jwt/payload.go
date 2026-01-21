package jwt

import (
	"alice/pkg/log"

	"github.com/gin-gonic/gin"
)

func extractClaims(c *gin.Context) Claims {
	claims, exists := c.Get(JwtPayloadKey)
	if !exists {
		return make(Claims)
	}

	return claims.(Claims)
}

func GetUserId(c *gin.Context) int64 {
	claims := extractClaims(c)
	id, err := claims.Int64(UserID)
	if err != nil {
		log.Errorf("get userId from jwt failed, err: %v", err)
		return 0
	}
	return id
}
