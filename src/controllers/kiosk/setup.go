package kiosk

import (
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/core/router"

	"sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/banner"
	"sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/menu"
)

func SetupController(rt router.Party) {
	api := rt.Party("/kiosk").AllowMethods(iris.MethodOptions)
	{
		api.Handle("POST", "/authorize", Authorize)
		aapi := api.Party("/", ValidateToken).AllowMethods(iris.MethodOptions)
		{
			menu.SetupController(aapi)
			banner.SetupController(aapi)
		}
	}
}
