package service

import (
	"github.com/kataras/iris/v12"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"
	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
)

func ProcessRequest(ctx iris.Context, request s.Request) (response s.Response, err error) {
	request.Header = s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")}
	response, err = request.Consume()
	return
}

func CreateServiceRequest(ctx iris.Context, service string) s.Request {
	host := cfg.Services[service]
	return s.Request{
		Uri:    host + ctx.Request().URL.String(),
		Method: ctx.Request().Method,
		Body:   ctx.Request().Body,
	}
}

func ForwardToService(ctx iris.Context, service string) (response s.Response, err error) {
	return ProcessRequest(ctx, CreateServiceRequest(ctx, service))
}
