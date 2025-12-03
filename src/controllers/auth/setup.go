package user

import (
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/core/router"

	m "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/middleware"
)

func SetupController(rt router.Party) {
	authapi := rt.Party("/auth").AllowMethods(iris.MethodOptions)
	{
		authapi.Handle("GET", "/token", Forward)
		authapi.Handle("POST", "/verify", Verify)
		authapi.Handle("POST", "/login", Login)
		authapi.Handle("POST", "/login/mobile", LoginMobile)
		authapi.Handle("POST", "/login/supervisor", LoginSupervisor)
		authapi.Handle("PUT", "/set-password", SetPassword)
		authapi.Handle("POST", "/forgot-password", ForgotPassword)
		authapi.Handle("GET", "/device/{deviceId}", GetDevice)
		authapi.Handle("PUT", "/device/{deviceId}", m.ValidateToken, SetDevice)
	}
}
