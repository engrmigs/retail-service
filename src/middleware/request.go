package middleware

import (
	"bytes"
	"io"
	"strconv"

	"github.com/kataras/iris/v12"

	ctr "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers"

	c "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/config"
	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
)

func DecryptRequest(ctx iris.Context) {
	method := ctx.Request().Method
	if method != "GET" && c.Conf.JWEPayload {
		dbytes, err := ctx.GetBody()
		if err != nil {
			ctr.ErrorResponse(ctx, iris.StatusInternalServerError, err)
			return
		}

		// if there is request body, specifically for DELETE method
		if len(dbytes) > 0 {
			dbytes, err = h.DecryptPayload(dbytes)
			if err != nil {
				ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
				return
			}

			ctx.Request().Body = io.NopCloser(bytes.NewBuffer(dbytes))
			ctx.Request().Header.Set("Content-Length", strconv.Itoa(len(dbytes)))
		}
	}
	ctx.Next()
}
