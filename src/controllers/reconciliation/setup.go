package reconciliation

import (
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/core/router"

	m "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/middleware"
)

func SetupController(rt router.Party) {
	rcnapi := rt.Party("/reconciliations").AllowMethods(iris.MethodOptions)
	{
		rcnapi.Handle("GET", "/", m.ValidatePermission("reconciliations", "read"), List)
		rcnapi.Handle("POST", "/", m.ValidatePermission("reconciliations", "create"), Add)
	}
}
