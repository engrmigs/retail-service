package zatca

import (
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/core/router"
)

func SetupController(rt router.Party) {
	zapi := rt.Party("/zatca").AllowMethods(iris.MethodOptions)
	{
		zapi.Handle("POST", "/", Onboard)
	}
}
