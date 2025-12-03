package project

import (
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/core/router"
	c "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers"
	m "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/middleware"
	p "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/project"
)

func SetupController(rt router.Party) {
	authapi := rt.Party("/projects", m.SetModule(p.Module)).AllowMethods(iris.MethodOptions)
	{
		authapi.Handle("GET", "/selection", c.ForwardRequest)
	}
}
