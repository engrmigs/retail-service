package tamara

import (
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/core/router"
)

func SetupController(rt router.Party) {
	tapi := rt.Party("/tamara").AllowMethods(iris.MethodOptions)
	{
		tapi.Handle("POST", "/", CreateOrder)
		tapi.Handle("DELETE", "/{checkoutId}/{orderId}", Cancel)
		tapi.Handle("GET", "/{orderId}", Get)
		tapi.Handle("PUT", "/{orderId}", Update)
		tapi.Handle("PUT", "/{orderId}/refund", Refund)
	}
}
