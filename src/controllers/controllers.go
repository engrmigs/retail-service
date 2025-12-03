package controllers

import (
	"errors"
	"strings"
	"time"

	"github.com/kataras/iris/v12"

	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"

	c "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/config"
	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"
)

type ErrorData struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

func GetDefaultErrorData(err error) h.ErrorData {
	errData := *h.GetError(h.DefaultErrorCode)
	if err != nil { // change default error description to error message
		// capitalize first letter
		msg := err.Error()
		errData.Description = strings.ToUpper(msg[:1]) + msg[1:]
	}

	return errData
}

func ReturnError(ctx iris.Context, code int, err error, errData *h.ErrorData, errs ...[]string) {
	if code == 0 {
		code = iris.StatusInternalServerError // default status code
	}
	ctx.StatusCode(code)
	msg := h.Failed
	if err != nil {
		msg = err.Error()
	}
	ret := iris.Map{"message": msg}
	if errData == nil {
		errData = h.GetError(h.DefaultErrorCode)
	}

	if len(errs) > 0 && len(errs[0]) > 0 {
		errData.Type = 2 // set type to 2
		ret["errors"] = errs[0]
	}

	ret["data"] = errData

	ctx.JSON(ret)
}

func getErrorData(ed []*h.ErrorData) *h.ErrorData {
	var err *h.ErrorData
	if len(ed) > 0 {
		err = ed[0]
	}
	return err
}

func ConflictError(ctx iris.Context, ed ...*h.ErrorData) {
	ReturnError(ctx, iris.StatusConflict, errors.New(h.Failed), getErrorData(ed))
}

func UnauthorizedError(ctx iris.Context, ed ...*h.ErrorData) {
	err := getErrorData(ed)
	if err == nil {
		err = h.GetError("USR401")
	}
	ReturnError(ctx, iris.StatusUnauthorized, errors.New(h.Unauthorized), err)
}

func InternalServerError(ctx iris.Context, err error, ed ...*h.ErrorData) {
	ReturnError(ctx, iris.StatusInternalServerError, err, getErrorData(ed))
}

func UnprocessableEntityError(ctx iris.Context, ed ...*h.ErrorData) {
	ReturnError(ctx, iris.StatusUnprocessableEntity, errors.New(h.ResourceNotExists), getErrorData(ed))
}

func BadRequestError(ctx iris.Context, errs []string, ed ...*h.ErrorData) {
	ReturnError(ctx, iris.StatusBadRequest, errors.New(h.RequestFailed), getErrorData(ed), errs)
}

func SuccessResponseWithMeta(ctx iris.Context, data, meta interface{}, msg ...string) {
	payload := iris.Map{"message": h.SuccessDefault}
	if data != nil {
		// check if data is m.Model
		if mdl, ok := data.(m.Model); ok {
			payload["data"] = mdl.Data
			if mdl.Pagination != nil {
				payload["meta"] = mdl.Pagination
			}
		} else {
			payload["data"] = data
		}
	}
	if meta != nil {
		payload["meta"] = meta
	}
	if len(msg) > 0 && msg[0] != "" {
		payload["message"] = msg[0]
	}

	if c.Conf.JWEPayload {
		ctx.Text(h.EncryptPayload(payload))
	} else {
		ctx.JSON(payload)
	}
}

func SuccessResponse(ctx iris.Context, data interface{}, msg ...string) {
	payload := iris.Map{"message": h.SuccessDefault}
	if data != nil {
		// check if data is m.Model
		if mdl, ok := data.(m.Model); ok {
			payload["data"] = mdl.Data
			if mdl.Pagination != nil {
				payload["meta"] = mdl.Pagination
			}
		} else {
			payload["data"] = data
		}
	}
	if len(msg) > 0 {
		payload["message"] = msg[0]
	}

	if c.Conf.JWEPayload {
		ctx.Text(h.EncryptPayload(payload))
	} else {
		ctx.JSON(payload)
	}
}

func ErrorResponse(ctx iris.Context, code int, err error, errors ...interface{}) {
	payload := iris.Map{
		"data":    GetDefaultErrorData(err),
		"message": h.Failed,
	}
	if len(errors) > 0 {
		payload["errors"] = errors[0]
	}

	if code == 0 {
		code = iris.StatusInternalServerError // default status code
	}
	ctx.StatusCode(code)
	ctx.JSON(payload)
}

// just forward the request
func ForwardRequest(ctx iris.Context) {
	contentType := ctx.GetHeader("Content-Type")
	contentType = strings.Split(contentType, ";")[0]
	switch contentType {
	case "text/csv":
	case "application/csv":
		DoCsvRequest(ctx, GetRequest(ctx))
	default:
		DoRequest(ctx, GetRequest(ctx))
	}
}

// get request from ctx
func GetRequest(ctx iris.Context) s.Request {
	// check if there set host on the context of request
	host := ctx.Values().GetString("host")

	if host == "" {
		host = cfg.Services[ctx.Params().Get("module")]
	}

	uri := host + ctx.Request().URL.String()

	return s.Request{
		Uri:    uri,
		Method: ctx.Request().Method,
		Body:   ctx.Request().Body,
	}
}

// just returns response and error
func ProcessRequest(ctx iris.Context, request s.Request) (response s.Response, err error) {
	request.Header = s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")}
	response, err = request.Consume()
	if err != nil {
		InternalServerError(ctx, err)
		return response, err
	}

	return response, err
}

// returns with status code and main response
func DoRequest(ctx iris.Context, request s.Request) {
	response, err := ProcessRequest(ctx, request)
	if err != nil {
		return
	}

	ctx.StatusCode(response.StatusCode)
	ctx.JSON(response)
}

// returns with status code and response with text/csv content
func DoCsvRequest(ctx iris.Context, request s.Request) {
	request.Header = s.Header{
		Authorization: ctx.GetHeader("Authorization"),
		XFids:         ctx.GetHeader("x-fids"),
	}
	request.ContentType = ctx.GetHeader("Content-Type")
	bytes, code, err := request.ConsumeRaw()
	if err != nil {
		InternalServerError(ctx, err)
	}
	if err != nil {
		return
	}

	ctx.StatusCode(code)
	responseWriter := ctx.ResponseWriter()
	responseWriter.Header().Add("Content-Disposition", "attachment;filename=file"+time.Now().Format("02Jan2006150405")+".csv")
	responseWriter.Write(bytes)
}
