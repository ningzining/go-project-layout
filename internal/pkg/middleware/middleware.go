package middleware

import "github.com/gin-gonic/gin"

func Setup(r *gin.Engine) {
	r.Use(Recovery(),
		Logger(),
		NoCache,
		Cors,
		Secure,
		RequestId(),
	)
}
