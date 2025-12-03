package zatca

import (
	"github.com/kataras/iris/v12"

	ctr "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers"
	u "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/user"
	z "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/zatca"
)

func Onboard(ctx iris.Context) {
	// get request data
	data := z.CsrData{}
	err := ctx.ReadJSON(&data)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

	device, response, err := z.Onboard(ctx.Values().Get("user").(u.Payload), ctx.GetHeader("Authorization"), data)
	if err != nil {
		sc := response.StatusCode
		if sc == 0 { // not yet sent to media service
			ctr.ErrorResponse(ctx, iris.StatusInternalServerError, err)
			return
		}
		ctx.StatusCode(sc)
		ctx.JSON(response)
		return
	}

	ctr.SuccessResponse(ctx, device)
}
