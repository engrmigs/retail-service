package middleware

import (
	"strings"

	"github.com/kataras/iris/v12"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"

	c "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers"
	u "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/user"
)

func ValidatePermission(module, permission string) func(iris.Context) {
	permissionHandler := func(ctx iris.Context) {
		user := ctx.Values().Get("user").(u.Payload)
		modules := user.Modules
		if len(modules) < 1 {
			c.UnauthorizedError(ctx, h.GetError("PRM401"))
			return
		}

		proceed := false
		for _, mod := range modules {
			name := strings.ToLower(mod.Name)
			if name == module {
				switch permission {
				case "read":
					if h.IsOne(mod.Read) {
						proceed = true
					}
				case "create":
					if h.IsOne(mod.Create) {
						proceed = true
					}
				case "update":
					if h.IsOne(mod.Update) {
						proceed = true
					}
				case "delete":
					if h.IsOne(mod.Delete) {
						proceed = true
					}
				}
			}
		}

		if !proceed {
			c.ConflictError(ctx, h.GetError("PRM409"))
			return
		}

		ctx.Next()
	}

	return permissionHandler
}
