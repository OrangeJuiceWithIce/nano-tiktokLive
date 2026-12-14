package response

import (
	"log"
	"net/http"

	"example.com/liveplatform/pkg/errno"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/kitex/pkg/kerrors"
)

func RPCError(c *app.RequestContext, err error) {

	bizErr, ok := kerrors.FromBizStatusError(err)

	if !ok {
		log.Printf("RPC failed: %v", err)

		c.JSON(http.StatusBadGateway, map[string]interface{}{
			"code":    20001,
			"message": "upstream service unavailable",
		})

		return
	}

	var status int

	switch bizErr.BizStatusCode() {

	case errno.InvalidParam:
		status = http.StatusBadRequest

	case errno.UserAlreadyExists:
		status = http.StatusConflict

	case errno.InvalidCredentials,
		errno.Unauthorized:
		status = http.StatusUnauthorized

	case errno.UserNotFound:
		status = http.StatusNotFound

	default:
		c.JSON(http.StatusBadGateway, map[string]interface{}{
			"code":    20001,
			"message": "upstream service unavailable",
		})

		return
	}

	c.JSON(status, map[string]interface{}{
		"code":    bizErr.BizStatusCode(),
		"message": bizErr.BizMessage(),
	})
}
