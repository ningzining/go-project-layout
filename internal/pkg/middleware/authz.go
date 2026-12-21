// Copyright 2022 Innkeeper Belm(孔令飞) <nosbelm@qq.com>. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file. The original repo for
// this file is https://github.com/marmotedu/miniblog.

package middleware

import (
	"alice/internal/pkg/response"
	"alice/internal/pkg/xerr"
	"log/slog"

	"github.com/gin-gonic/gin"
)

const (
	XUserIDKey = "X-UserID"
)

// Auther 用来定义授权接口实现.
// sub: 操作主题，obj：操作对象, act：操作
type Auther interface {
	Authorize(sub, obj, act string) (bool, error)
}

// Authz 是 Gin 中间件，用来进行请求授权.
func Authz(a Auther) gin.HandlerFunc {
	return func(c *gin.Context) {
		sub := c.GetString(XUserIDKey)
		obj := c.Request.URL.Path
		act := c.Request.Method

		slog.Debug("Build authorize context", "sub", sub, "obj", obj, "act", act)
		if allowed, _ := a.Authorize(sub, obj, act); !allowed {
			response.Error(c, xerr.ErrUnauthorized)
			c.Abort()
			return
		}
	}
}
