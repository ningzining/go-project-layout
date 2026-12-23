package response

import (
	"alice/internal/pkg/xerr"
	"net/http"

	"github.com/gin-gonic/gin"
)

type R struct {
	Code string      `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

type PageData struct {
	Total int64       `json:"total"`
	List  interface{} `json:"list"`
}

func OK(ctx *gin.Context, data interface{}) {
	ctx.JSON(http.StatusOK, R{Code: "OK", Msg: "", Data: data})
}

func PageOK(ctx *gin.Context, data interface{}, total int64) {
	ctx.JSON(http.StatusOK, R{Code: "OK", Msg: "", Data: PageData{Total: total, List: data}})
}

func Error(ctx *gin.Context, err error) {
	httpCode, code, msg := xerr.Decode(err)
	ctx.JSON(httpCode, R{Code: code, Msg: msg})
}
