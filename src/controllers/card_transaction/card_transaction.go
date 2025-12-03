package card_transaction

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/kataras/iris/v12"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"

	c "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers"
	mod "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/card_transaction"
	o "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/order"
	t "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/tamara"
	u "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/user"
	_ "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/views/base"
	_ "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/views/common"
)

// @Summary Get List of Transactions
// @Description get list of items
// @Tags		base
// @Accept		json
// @Produce		json
// @Param   page	query	int	false	"Page for pagination"
// @Param   limit	query	int	false	"Page Size"
// @Param SampleFilter query base.FilterBaseRequest false "Filter item"
// @Success 200	{object} 	base.BaseListView		"success"
// @Failure 400 {object}  	common.ErrorResponse 	"error"
// @Failure 403 {object}  	common.ErrorResponse 	"forbidden error"
// @Failure 422 {object}  	common.ErrorResponse 	"unprocessable entity error"
// @Router /base [get]
func List(ctx iris.Context) {
	user := ctx.Values().Get("user").(u.Payload)
	// get query filter first for transactionType and status
	temp := mod.CardTransaction{}
	err := ctx.ReadQuery(&temp)
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}
	// set projectId and branchId
	ct := mod.Set(user)
	temp.ProjectId = ct.ProjectId
	temp.BranchId = ct.BranchId
	temp.TransactionType = &mod.Payment // return card payments only

	sp := h.SortPagination{}
	err = ctx.ReadQuery(&sp)
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}

	search := ctx.Request().URL.Query().Get("search")
	filter := mod.SetSearchPayload(search, temp)

	data, sc, err := mod.List(filter, m.BsonMap{
		"_id":       1,
		"status":    1,
		"details":   1,
		"createdAt": 1,
	}, &sp)
	if err != nil {
		c.ErrorResponse(ctx, sc, err)
		return
	}

	// transform to needed response format
	res := []o.Order{} // make use of Order struct as return holder
	for _, a := range data {
		details := a.Details
		res = append(res, o.Order{
			ID:                a.ID,
			TotalAmount:       o.StringToFloat(details.TransactionAmount),
			TransactionNumber: details.TransactionNumber,
			Status:            a.GetStatusString(),
			CreatedAt:         a.CreatedAt,
		})
	}

	c.SuccessResponseWithMeta(ctx, res, sp)
}

// @Summary Add Card Transaction
// @Description add card transaction
// @Tags		cart
// @Accept		json
// @Produce		json
// @Param SampleRequest body cv.AddCardTransactionRequest true "Create Card Transaction"
// @Success 200 {object}	cv.CardTransactionView			"success"
// @Failure 500 {object}  	common.ErrorResponse 	"error"
// @Router /my_cart/items [post]
func Add(ctx iris.Context) {
	user := ctx.Values().Get("user").(u.Payload)
	data := mod.Set(user)
	err := ctx.ReadJSON(&data)
	if err != nil {
		c.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

	data.TransactionType = &mod.Payment // force to payment
	data.Status = &mod.Pending          // set to pending
	err = data.Insert()
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}

	// return the needed data for instant refund also
	details := data.Details
	c.SuccessResponse(ctx, o.Order{ // make use of Order struct as return holder
		ID:                data.ID,
		TotalAmount:       o.StringToFloat(details.TransactionAmount),
		TransactionNumber: details.TransactionNumber + details.Date,
		CardNumber:        details.CardNumber,
		CardType:          details.CardType,
	})
}

// @Summary Get Card Transaction Details
// @Description get transaction number, amount and card number by ID
// @Tags		base
// @Accept		json
// @Produce		json
// @Success 200	{object} 	base.BaseListView		"success"
// @Failure 400 {object}  	common.ErrorResponse 	"error"
// @Failure 403 {object}  	common.ErrorResponse 	"forbidden error"
// @Failure 422 {object}  	common.ErrorResponse 	"unprocessable entity error"
// @Router /base [get]
func Get(ctx iris.Context) {
	ID := ctx.Params().Get("ID")
	data, sc, err := mod.FindOne(m.BsonMap{"_id": ID}, m.BsonMap{
		"_id":       1,
		"status":    1,
		"details":   1,
		"createdAt": 1,
	})
	if err != nil {
		c.ErrorResponse(ctx, sc, err)
		return
	}

	details := data.Details
	if details != nil {
		c.SuccessResponse(ctx, o.Order{ // make use of Order struct as return holder
			ID:                ID,
			TotalAmount:       o.StringToFloat(details.TransactionAmount),
			TransactionNumber: details.TransactionNumber,
			CardType:          details.CardType,
			CardNumber:        details.CardNumber,
			Source:            details.Source,
			Date:              details.Date,
			Status:            data.GetStatusString(),
			CreatedAt:         data.CreatedAt,
		})
		return
	}

	c.UnprocessableEntityError(ctx)
}

// @Summary Update Card Payment to Refund
// @Description save refund transaction and set the status to Refunded
// @Tags		base
// @Accept		json
// @Produce		json
// @Success 200	{object} 	base.BaseListView		"success"
// @Failure 400 {object}  	common.ErrorResponse 	"error"
// @Failure 403 {object}  	common.ErrorResponse 	"forbidden error"
// @Failure 422 {object}  	common.ErrorResponse 	"unprocessable entity error"
// @Router /base [get]
func Refund(ctx iris.Context) {
	user := ctx.Values().Get("user").(u.Payload)
	ID := ctx.Params().Get("ID")
	temp, sc, err := mod.FindOne(
		m.BsonMap{
			"_id": ID,
		}, m.BsonMap{
			"_id":             1,
			"transactionType": 1,
			"status":          1,
			"details":         1,
		})
	if err != nil {
		c.ErrorResponse(ctx, sc, err)
		return
	}

	if temp.ID == nil {
		c.BadRequestError(ctx, nil, h.ErrorsMap["CPYTXN400"])
		return
	}

	if *temp.TransactionType != mod.Payment {
		c.BadRequestError(ctx, nil, h.ErrorsMap["CPYTXN400"])
		return
	}

	status := mod.PendingRefunded
	if *temp.Status == status {
		c.BadRequestError(ctx, nil, h.ErrorsMap["CPYREF409"])
		return
	}

	// update original transaction accordingly
	if mod.ProcessedStatus[*temp.Status] { // if already processed
		status = mod.Refunded // set status to refunded instead
	}

	data := mod.Set(user)
	details := temp.Details // get the original details first
	if details != nil {
		switch strings.ToLower(details.CardType) {
		case t.SmallCaseName:
			tamaraId := details.TransactionNumber
			// get current status first
			tamaraData, sc, err := t.Get(tamaraId)
			if err != nil {
				c.ReturnError(ctx, sc, err, h.ErrorsMap["INSAPP422"])
				return
			}
			ts := tamaraData.Status
			if ts != t.Captured { // if not yet fuly capture, reject the refund
				c.ErrorResponse(ctx, t.StatusCodeMap[ts], errors.New(strings.Split(t.ErrorMessageMap[ts], ". ")[0]))
				return
			}

			// update the original details first based on tamara details
			consumer := tamaraData.Consumer
			if consumer != nil {
				details.CardNumber = consumer.PhoneNumber
			}
			details.TransactionType = tamaraData.PaymentType // PAY_BY_INSTALMENTS
			installments := tamaraData.Instalments
			if installments != nil {
				details.ApprovalNumber = fmt.Sprint(*installments) // 4: number of installments
			}
			(mod.CardTransaction{
				ID:      ID,
				Details: details,
			}).Update()

			// then refund
			tamaraData, sc, err = (&t.Data{
				TotalAmount: &t.Amount{
					Amount:   o.StringToFloat(details.TransactionAmount),
					Currency: "SAR",
				},
				Comment: "Unprocessed payment",
			}).Refund(tamaraId)
			if err != nil {
				c.ReturnError(ctx, sc, err, h.ErrorsMap["INSREF422"])
				return
			}
			details.Date = time.Now().Format(o.CardPaymentDateLayout)
			refundId := tamaraData.RefundId
			data.ReferenceNumber = refundId
			details.TransactionNumber = refundId // save the refundId
			data.Details = details
		}
	}

	(mod.CardTransaction{
		ID:     ID,
		Status: &status,
	}).Update()

	// then insert new refund txn
	// get data.Data
	err = ctx.ReadJSON(&data)
	if err != nil {
		c.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

	orderId := data.OrderId
	data.OrderId = "" // empty to not include in saving

	data.TransactionType = &mod.Refund // force to refund
	data.Status = &status              // set to pending refunded

	err = data.Insert()
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}

	if orderId != "" {
		// add the card refund data to the order so this will be decreased on the total amount to be refunded
		data.UpdateOrder(orderId, ID)
	}

	c.SuccessResponse(ctx, iris.Map{"_id": data.ID})
}
