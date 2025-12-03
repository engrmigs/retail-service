package card_transaction

import (
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/core/router"

	m "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/middleware"
)

func SetupController(rt router.Party) {
	crtapi := rt.Party("/card-transactions").AllowMethods(iris.MethodOptions)
	{
		crtapi.Handle("GET", "/", m.ValidatePermission("unprocessed payments", "read"), List)
		crtapi.Handle("GET", "/{ID}", m.ValidatePermission("unprocessed payments", "read"), Get)
		crtapi.Handle("POST", "/", m.ValidatePermission("unprocessed payments", "create"), Add)
		crtapi.Handle("POST", "/{ID}/refund", m.ValidatePermission("unprocessed payments", "update"), Refund)
	}
}
