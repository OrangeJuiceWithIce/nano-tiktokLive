package middleware

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"example.com/liveplatform/pkg/auth"
	"example.com/liveplatform/pkg/errno"

	"github.com/bytedance/gopkg/cloud/metainfo"
	"github.com/cloudwego/hertz/pkg/app"
)

func JWTAuth() app.HandlerFunc {

	return func(
		ctx context.Context,
		c *app.RequestContext,
	) {

		// 1. 获取 Authorization Header
		authorization := string(
			c.Request.Header.Peek("Authorization"),
		)

		// 2. 解析 Bearer Token
		parts := strings.Fields(authorization)

		if len(parts) != 2 ||
			!strings.EqualFold(parts[0], "Bearer") {

			unauthorized(c)
			return
		}

		// 3. 验证 JWT
		uid, err := auth.VerifyToken(parts[1])

		if err != nil {
			unauthorized(c)
			return
		}

		// 4. 保存当前 HTTP 请求的用户身份
		c.Set("user_id", uid)

		// 5. 添加需要跨进程透传的信息
		ctx = metainfo.WithValue(
			ctx,
			"USER_ID",
			strconv.FormatInt(uid, 10),
		)

		// 6. 执行后续 Handler
		c.Next(ctx)
	}
}

func unauthorized(c *app.RequestContext) {

	c.Response.Header.Set(
		"WWW-Authenticate",
		"Bearer",
	)

	c.JSON(http.StatusUnauthorized, map[string]interface{}{
		"code":    errno.Unauthorized,
		"message": "unauthorized",
	})

	c.Abort()
}
