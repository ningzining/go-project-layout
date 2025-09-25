package middleware

import "github.com/gin-gonic/gin"

func Setup(r *gin.Engine) {
	r.Use(RequestId()).
		Use(gin.Recovery()).
		Use(Logger()).
		Use(NoCache).
		Use(Cors).
		Use(Secure)
}
