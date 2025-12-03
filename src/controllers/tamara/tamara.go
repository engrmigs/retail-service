package tamara

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	"image/png"
	"os"
	"time"

	"github.com/kataras/iris/v12"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"

	ctr "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers"
	crt "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/cart"
	mcrt "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/menu_cart"
	br "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/branch"
	ct "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/card_transaction"
	o "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/order"
	qr "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/qr"
	t "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/tamara"
	u "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/user"
)

func CreateOrder(ctx iris.Context) {
	cart, sc, err := crt.GetUserCart(ctx, true, nil)
	if err != nil {
		ctr.ErrorResponse(ctx, sc, err)
		return
	}

	// if no cart items, check menu items
	if len(cart.Items) == 0 {
		cart, sc, err = mcrt.GetUserCart(ctx, true)
		if err != nil {
			ctr.ErrorResponse(ctx, sc, err)
			return
		}

		// get summary
		cart.ComputeMenuSummary()
	} else {
		// get summary
		cart.ComputeSummary(false)
	}

	temp := crt.ComputeAll(ctx, cart)
	if temp == nil {
		return
	}
	cart = *temp
	bid := cart.BranchId

	data := t.Data{}
	err = ctx.ReadJSON(&data)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}
	locale := data.Locale
	if locale == "" {
		data.Locale = "ar_SA" // default
	}
	totalAmount := cart.Summary.TotalAmount
	data.Amount = &t.Amount{
		Currency: "SAR",
		Amount:   totalAmount,
	}
	storeCode := data.StoreCode
	if storeCode == "" {
		storeCode = "Main" // default
	}
	data.AdditionalData = &t.AdditionalData{
		StoreCode: storeCode,
	}
	data.StoreCode = "" // empty since no need

	sc, err = data.CreateOrder()
	if err != nil {
		ctr.ErrorResponse(ctx, sc, err)
		return
	}
	orderId := data.OrderId

	if sc != iris.StatusOK {
		ctr.BadRequestError(ctx, nil, h.GetError("TMRORD400"))
		return
	}

	// insert as card transaction
	user := ctx.Values().Get("user").(u.Payload)
	ctxn := ct.Set(user)
	ctxn.TransactionType = &ct.Payment
	ctxn.Status = &ct.Pending
	ctxn.ReferenceNumber = orderId
	ctxn.Details = &o.TerminalData{
		Date:              time.Now().Format(o.CardPaymentDateLayout),
		CardType:          t.Name,
		TransactionNumber: orderId,
		TransactionAmount: o.GetTransactionAmount(totalAmount),
		Source:            t.Name,
	}
	ctxn.Insert()
	ctid := ctxn.ID

	qrCode, err := qr.Encode(data.CheckoutDeeplink)
	if err != nil {
		ctr.UnprocessableEntityError(ctx)
		return
	}

	b := []byte{}
	f, err := os.Open("./storage/images/ateon.jpg")
	if err == nil {
		defer f.Close()
		image, _, err := image.Decode(f)
		if err == nil {
			buf := new(bytes.Buffer)
			err := png.Encode(buf, image)
			if err == nil {
				b = buf.Bytes()
			}
		}
	}

	qrCode, err = qr.AddWatermark(qrCode, b)
	if err != nil {
		ctr.InternalServerError(ctx, err)
		return
	}

	// get branch name for displaying purposes
	branchName := ""
	branch, _, err := br.FindOne(m.BsonMap{"_id": bid}, nil, ctx.GetHeader("Authorization"))
	if err == nil {
		branchName = branch.Name
	}

	ctr.SuccessResponse(ctx, iris.Map{
		"qrCode":           base64.StdEncoding.EncodeToString(qrCode),
		"tamaraId":         orderId,
		"checkoutId":       data.CheckoutId,
		"cardTransationId": ctid,
		"amount":           totalAmount,
		"branchName":       branchName,
	})
}

func Cancel(ctx iris.Context) {
	data, sc, _ := t.Cancel(ctx.Params().Get("checkoutId"), ctx.Params().Get("orderId"))
	if sc != iris.StatusOK {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, errors.New(data.Message))
		return
	}

	ctr.SuccessResponse(ctx, nil)
}

func Get(ctx iris.Context) {
	data, sc, _ := t.Get(ctx.Params().Get("orderId"))
	if sc != iris.StatusOK {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, errors.New(data.Message))
		return
	}

	ctr.SuccessResponse(ctx, data)
}

func Update(ctx iris.Context) {
	data, sc, _ := t.UpdateReferenceId(ctx.Params().Get("orderId"), "eyy")
	if sc != iris.StatusOK {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, errors.New(data.Message))
		return
	}

	ctr.SuccessResponse(ctx, nil)
}

func Refund(ctx iris.Context) {
	data := t.Data{}
	err := ctx.ReadJSON(&data)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}
	data, sc, _ := data.Refund(ctx.Params().Get("orderId"))
	if sc != iris.StatusOK {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, errors.New(data.Message))
		return
	}

	ctr.SuccessResponse(ctx, data)
}
