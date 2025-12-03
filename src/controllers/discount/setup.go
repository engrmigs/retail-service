package discount

import (
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/core/router"
	c "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers"
	m "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/middleware"
	d "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/discount"
)

func SetupController(rt router.Party) {
	dapi := rt.Party("/discounts", m.SetModule(d.Module)).AllowMethods(iris.MethodOptions)
	{
		dapi.Handle("GET", "/", c.ForwardRequest)
		dapi.Handle("GET", "/{ID}", c.ForwardRequest)
		dapi.Handle("GET", "/filter", Filter)
	}
}
