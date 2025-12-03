package product

import (
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/core/router"
)

func SetupController(rt router.Party) {
	papi := rt.Party("/products").AllowMethods(iris.MethodOptions)
	{
		papi.Handle("GET", "/", List)
		papi.Handle("GET", "/{ID}/variants", GetVariants)
		papi.Handle("GET", "/{ID}/related-products", GetRelatedProducts)
	}
}
