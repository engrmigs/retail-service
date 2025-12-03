package base

import (
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/core/router"
)

func SetupController(rt router.Party) {
	oapi := rt.Party("/base").AllowMethods(iris.MethodOptions)
	{
		oapi.Handle("GET", "/", List)
		oapi.Handle("GET", "/{ID}", Show)
		oapi.Handle("GET", "/filter", Filter)
		oapi.Handle("POST", "/raw", Raw)
		oapi.Handle("POST", "/find-by-ids", FindByIds)
		oapi.Handle("POST", "/", Insert)
		oapi.Handle("POST", "/bulk", InsertMany)
		oapi.Handle("PUT", "/{ID}", Update)
		oapi.Handle("PUT", "/bulk", UpdateMany)
		oapi.Handle("DELETE", "/{ID}", Delete)
		oapi.Handle("DELETE", "/bulk", DeleteMany)
	}
}
