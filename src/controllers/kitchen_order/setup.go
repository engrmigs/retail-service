package kitchen_order

import (
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/core/router"

	m "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/middleware"
)

func SetupController(rt router.Party) {
	koapi := rt.Party("/kitchen-orders").AllowMethods(iris.MethodOptions)
	{
		koapi.Handle("GET", "/", m.ValidatePermission("kitchen orders", "read"), List)
		koapi.Handle("GET", "/{ID}", m.ValidatePermission("kitchen orders", "read"), Show)
		koapi.Handle("GET", "/kanban", m.ValidatePermission("kitchen orders", "read"), GetKanban)
		// koapi.Handle("POST", "/", m.ValidatePermission("kitchen orders", "create"), Add)
		koapi.Handle("PUT", "/{ID}", m.ValidatePermission("kitchen orders", "update"), Update)
		koapi.Handle("PUT", "/{ID}/move", m.ValidatePermission("kitchen orders", "update"), Move)
	}
}
