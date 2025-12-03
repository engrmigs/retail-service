package cart

import (
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/core/router"

	m "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/middleware"
)

func SetupController(rt router.Party) {
	crtapi := rt.Party("/carts").AllowMethods(iris.MethodOptions)
	{
		crtapi.Handle("GET", "/", m.ValidatePermission("cart", "read"), Get)
		crtapi.Handle("POST", "/items", m.ValidatePermission("cart", "create"), Add)
		crtapi.Handle("PUT", "/items/{ID}", m.ValidatePermission("cart", "update"), Update)
		crtapi.Handle("DELETE", "/clear", m.ValidatePermission("cart", "delete"), Clear)
		crtapi.Handle("DELETE", "/items/{ID}", m.ValidatePermission("cart", "delete"), Delete)
	}
}
