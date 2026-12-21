package response

import (
	"alice/internal/pkg/xerr"
	"net/http"

	"github.com/gin-gonic/gin"
)

type R struct {
	Code string `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}

func OK(ctx *gin.Context, data any) {
	ctx.JSON(http.StatusOK, R{Code: "OK", Msg: "", Data: data})
}

func Error(ctx *gin.Context, err error) {
	if err != nil {
		httpCode, code, msg := xerr.Decode(err)
		ctx.JSON(httpCode, R{
			Code: code,
			Msg:  msg,
		})
		return
	}
	ctx.JSON(http.StatusOK, R{
		Code: "OK",
		Msg:  "",
	})
}
