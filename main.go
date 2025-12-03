package main

import (
	"log"
	"os"
	"time"

	swagger "github.com/iris-contrib/swagger"
	"github.com/joho/godotenv"
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/middleware/logger"
	"github.com/kataras/iris/v12/middleware/recover"

	"github.com/iris-contrib/swagger/swaggerFiles"
	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
	_ "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/docs"
	auth "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/auth"
	bn "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/banner"
	base "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/base"
	br "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/branch"
	ct "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/card_transaction"
	crt "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/cart"
	cat "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/category"
	cout "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/checkout"
	d "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/discount"
	home "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/home"
	ksk "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/kiosk"
	ko "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/kitchen_order"
	mn "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/menu"
	o "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/order"
	prd "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/product"
	prj "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/project"
	rcn "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/reconciliation"
	t "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/tamara"
	z "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/zatca"
	m "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/middleware"
)

// @title Vessell Order API
// @version 1.0
// @description Orders Microservice for Vessell.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url https://www.yondu.com/
// @contact.email jvillahermosa@yondu.com

// @BasePath /api/v1

func setUpSwagger(app *iris.Application) {
	// Configure the swagger UI page.
	swaggerUI := swagger.Handler(swaggerFiles.Handler,
		swagger.URL("/swagger/swagger.json"), // The url pointing to API definition.
		swagger.DeepLinking(true),
		swagger.Prefix("/swagger"),
	)
	app.Get("/swagger", swaggerUI)
	app.Get("/swagger/{any:path}", swaggerUI)
}

func init() {
	if err := godotenv.Load(); err != nil {
		log.Print("No .env file found")
	}
}

func main() {
	app := iris.New()
	app.Logger().SetLevel("debug")
	app.Use(recover.New())
	app.Use(logger.New())

	loc, e := time.LoadLocation("Asia/Riyadh")
	if e == nil {
		time.Local = loc
	}

	cfg.Init()
	if os.Getenv("ENV") != "production" || os.Getenv("ENV") != "prod" {
		setUpSwagger(app)
	}

	crs := func(ctx iris.Context) {
		ctx.Header("Access-Control-Allow-Origin", "*")
		ctx.Header("Access-Control-Allow-Credentials", "true")
		ctx.Header("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		ctx.Header("Access-Control-Allow-Headers", "Access-Control-Allow-Origin, Content-Type, Authorization, X-Forwarded-For")
		ctx.Header("X-Frame-Options", "sameorigin")
		ctx.Header("Content-Security-Policy", "self")
		ctx.Header("X-Content-Type-Options", "nosniff")
		ctx.Header("Content-Type", "application/json")
		ctx.Header("Referrer-Policy", "origin")
		ctx.Header("X-XSS-Protection", "1; mode=block")

		if ctx.Method() != "OPTIONS" {
			ctx.Next()
		}
	}

	// Homepage
	app.Get("/", crs, func(ctx iris.Context) {
		ctx.JSON("Hello World!")

	})

	api := app.Party("/api/v1", crs, m.DecryptRequest).AllowMethods(iris.MethodOptions)
	{
		base.SetupController(api)
		auth.SetupController(api)
		br.SetupController(api)
		prj.SetupController(api)
		ksk.SetupController(api)

		aapi := api.Party("/", m.ValidateToken).AllowMethods(iris.MethodOptions)
		{
			home.SetupController(aapi)
			prd.SetupController(aapi)
			cat.SetupController(aapi)
			crt.SetupController(aapi)
			cout.SetupController(aapi)
			o.SetupController(aapi)
			ct.SetupController(aapi)
			d.SetupController(aapi)
			t.SetupController(aapi)
			rcn.SetupController(aapi)
			mn.SetupController(aapi)
			ko.SetupController(aapi)
			z.SetupController(aapi)
			bn.SetupController(aapi)
		}
	}

	app.Run(iris.Addr(":8287"), iris.WithoutServerError(iris.ErrServerClosed))
}
