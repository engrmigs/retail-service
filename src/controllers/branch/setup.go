package branch

import (
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/core/router"
	c "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers"
	m "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/middleware"
	b "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/branch"
)

func SetupController(rt router.Party) {
	authapi := rt.Party("/branches", m.SetModule(b.Module)).AllowMethods(iris.MethodOptions)
	{
		authapi.Handle("GET", "/dropdown", c.ForwardRequest)
	}
}
