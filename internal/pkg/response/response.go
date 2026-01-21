package result

import (
	"alice/internal/pkg/xerr"
	"alice/pkg/log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
)

type R struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}

func OK(ctx *gin.Context, data any) {
	ctx.JSON(http.StatusOK, R{Code: 200, Msg: "OK", Data: data})
}

func Error(ctx *gin.Context, err error) {
	errcode := xerr.ServerCommonError
	errmsg := "服务器开小差啦，稍后再来试一试"

	causeErr := errors.Cause(err)                // err类型
	if e, ok := causeErr.(*xerr.CodeError); ok { //自定义错误类型
		// 自定义CodeError
		errcode = e.GetErrCode()
		errmsg = e.GetErrMsg()
	}
	log.Errorf("【API-ERR】 : %+v ", err)
	ctx.JSON(http.StatusOK, R{
		Code: errcode,
		Msg:  errmsg,
	})
}
