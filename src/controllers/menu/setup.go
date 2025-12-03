package menu

import (
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/core/router"

	co "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/checkout"
	c "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/menu_cart"
	m "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/middleware"
)

func SetupController(rt router.Party) {
	mapi := rt.Party("/menus").AllowMethods(iris.MethodOptions)
	{
		mapi.Handle("GET", "/categories", GetCategories)
		mapi.Handle("GET", "/", List)
		mapi.Handle("GET", "/{ID}", Show)

		crtapi := mapi.Party("/carts").AllowMethods(iris.MethodOptions)
		{
			crtapi.Handle("GET", "/", m.ValidatePermission("cart", "read"), c.Get)
			crtapi.Handle("POST", "/items", m.ValidatePermission("cart", "create"), c.Add)
			crtapi.Handle("PUT", "/items/{ID}", m.ValidatePermission("cart", "update"), c.Update)
			crtapi.Handle("DELETE", "/clear", m.ValidatePermission("cart", "delete"), c.Clear)
			crtapi.Handle("DELETE", "/items/{ID}", m.ValidatePermission("cart", "delete"), c.Delete)
		}

		mapi.Handle("GET", "/order-types", m.ValidatePermission("transactions", "create"), GetOrderTypes)
		mapi.Handle("GET", "/tables", m.ValidatePermission("transactions", "create"), GetTables)
		mapi.Handle("GET", "/waiters", m.ValidatePermission("transactions", "create"), GetWaiters)

		coutapi := mapi.Party("/checkout").AllowMethods(iris.MethodOptions)
		{
			coutapi.Handle("POST", "/", m.ValidatePermission("transactions", "create"), Checkout)
			coutapi.Handle("GET", "/payments", co.Payments)
			coutapi.Handle("GET", "/loyalty-membership", co.GetLoyaltyMembership)
		}
	}
}
