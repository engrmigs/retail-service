package middleware

import (
	"encoding/json"
	"strings"

	"github.com/kataras/iris/v12"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"
	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
	c "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers"
	p "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/permission"
	u "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/user"
)

func ValidateToken(ctx iris.Context) {
	module := "token"
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/auth/" + module,
		Method: "GET",
		Header: s.Header{Authorization: ctx.GetHeader("Authorization")},
	}
	response, err := request.Consume()
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}

	if response.StatusCode == iris.StatusOK {
		// store user info
		usr := u.Payload{}
		j, _ := json.Marshal(response.Data)
		json.Unmarshal(j, &usr)

		// need to reject token if from website or kiosk
		userId := usr.ID
		if strings.HasPrefix(userId, "kiosk-") || strings.HasPrefix(userId, "website-") {
			c.UnauthorizedError(ctx, h.GetError("USR401"))
			return
		}

		// append permissions
		modules := usr.Modules
		mappedPermission := map[string]p.PermissionModule{}
		for _, mod := range modules {
			mappedPermission[strings.ToLower(mod.Name)] = mod
		}

		ctx.Values().Set("user", usr)
		ctx.Values().Set("permissions", mappedPermission)

		reqQuery := ctx.Request().URL.Query()

		// reqQuery.Add("userId", usr.ID) // causes media-service userId issue
		if usr.ProjectId != "" {
			reqQuery.Add("projectId", usr.ProjectId)
		}
		ctx.Request().URL.RawQuery = reqQuery.Encode()

		ctx.Next()
	} else {
		ctx.StatusCode(response.StatusCode)
		ctx.JSON(response)
	}
}

func SetModule(module string) func(iris.Context) {
	return func(ctx iris.Context) {
		ctx.Params().Set("module", module)
		ctx.Next()
	}
}
