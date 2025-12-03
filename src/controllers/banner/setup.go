package banner

import (
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/core/router"
)

func SetupController(rt router.Party) {
	authapi := rt.Party("/banners").AllowMethods(iris.MethodOptions)
	{
		authapi.Handle("GET", "/{platform}", List)
	}
}
