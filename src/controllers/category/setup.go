package category

import (
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/core/router"
)

func SetupController(rt router.Party) {
	catapi := rt.Party("/categories").AllowMethods(iris.MethodOptions)
	{
		catapi.Handle("GET", "/", List)
	}
}
