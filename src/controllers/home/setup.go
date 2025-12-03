package home

import (
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/core/router"
)

func SetupController(rt router.Party) {
	hapi := rt.Party("/home").AllowMethods(iris.MethodOptions)
	{
		hapi.Handle("GET", "/", Get)
	}
}
