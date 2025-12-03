package checkout

import (
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/core/router"

	m "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/middleware"
)

func SetupController(rt router.Party) {
	coutapi := rt.Party("/checkout").AllowMethods(iris.MethodOptions)
	{
		coutapi.Handle("POST", "/", m.ValidatePermission("transactions", "create"), Checkout)
		coutapi.Handle("GET", "/payments", Payments)
		coutapi.Handle("POST", "/compute-price", ComputePrice)
		coutapi.Handle("GET", "/loyalty-membership", GetLoyaltyMembership)
	}
}
