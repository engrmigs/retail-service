package order

import (
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/core/router"

	m "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/middleware"
)

func SetupController(rt router.Party) {
	oapi := rt.Party("/orders").AllowMethods(iris.MethodOptions)
	{
		oapi.Handle("GET", "/", List)
		oapi.Handle("GET", "/{ID}", Show)
		oapi.Handle("PUT", "/{ID}/resume", m.ValidatePermission("cart", "create"), Resume)
		oapi.Handle("GET", "/{ID}/receipt", GetReceipt)
		oapi.Handle("GET", "/{ID}/print", PrintReceipt)
		oapi.Handle("POST", "/send-email", EmailReceipt)
		oapi.Handle("POST", "/send-sms", SmsReceipt)
		oapi.Handle("POST", "/{ID}/return/initiate", m.ValidatePermission("transactions", "update"), m.ValidatePermission("returns", "create"), InitiateReturn)
		oapi.Handle("POST", "/{ID}/return", m.ValidatePermission("transactions", "update"), m.ValidatePermission("returns", "create"), Return)
		oapi.Handle("POST", "/{ID}/refund", m.ValidatePermission("transactions", "update"), m.ValidatePermission("returns", "update"), Refund)
		oapi.Handle("GET", "/{ID}/refund/options", GetRefundOptions)
		oapi.Handle("POST", "/{ID}/cancel", m.ValidatePermission("transactions", "delete"), Cancel)
		oapi.Handle("POST", "/{ID}/reprocess/initiate", m.ValidatePermission("transactions", "create"), InitiateReprocess)
		oapi.Handle("POST", "/{ID}/reprocess/compute", m.ValidatePermission("transactions", "create"), ReprocessCompute)
		oapi.Handle("PUT", "/{ID}/reprocess", m.ValidatePermission("transactions", "create"), Reprocess)
		oapi.Handle("POST", "/{ID}/pay", m.ValidatePermission("transactions", "create"), Pay)
	}
}
