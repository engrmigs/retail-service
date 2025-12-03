package checkout

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/kataras/iris/v12"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"

	ctr "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers"
	crt "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/cart"
	hlp "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/helpers"
	b "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/branch"
	bs "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/branch_stock"
	ct "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/card_transaction"
	c "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/cart"
	ci "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/cart_item"
	co "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/checkout"
	con "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/contact"
	cust "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/customer"
	dc "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/data_counter"
	lm "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/loyalty_membership"
	lp "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/loyalty_program"
	opm "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/offline_payment_method"
	o "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/order"
	oi "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/order_invoice"
	p "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/permission"
	prj "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/project"
	r "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/refundable"
	t "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/tamara"
	u "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/user"
)

// @Summary Cart Checkout
// @Description create an order record
// @Accept		json
// @Produce		json
// @Success 200 {object}	response			    "success"
// @Failure 400 {object}  	common.ErrorResponse 	"bad request error"
// @Failure 500 {object}  	common.ErrorResponse 	"error"
// @Router /checkout/compute-price [post]
func Checkout(ctx iris.Context) {
	// get cart first with custom product projection
	cart, sc, err := crt.GetUserCart(ctx, true, m.BsonMap{
		"name":        1, // for errors
		"hasVariants": 1, // for variants mapping

		// for compute summary
		"basePrice":           1,
		"tax":                 1,
		"discountComputation": 1,

		// for stocks validation
		"maxOrder":            1,
		"minOrder":            1,
		"outOfStockBehaviour": 1,
		"projectId":           1,

		// for invoice
		"description": 1,
		"mediaIds":    1,
		"sku":         1,
		"returnable":  1,
		"returnDays":  1,
		"translation": 1,
	})
	if err != nil {
		ctr.ErrorResponse(ctx, sc, err)
		return
	}
	// get summary
	cart.ComputeSummary(false)

	// check products if existing under project
	user := ctx.Values().Get("user").(u.Payload)
	upid := user.ProjectId
	uid := user.ID
	bid := cart.BranchId
	cart.ProjectId = upid
	err = cart.ValidateProducts()
	if err != nil {
		ctr.ErrorResponse(ctx, sc, err)
		return
	}

	// then process order
	data := o.CheckoutOrder{}
	err = ctx.ReadJSON(&data)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

	// apply discount
	ctx.Values().Set("paymentId", data.PaymentId)
	cart, err = crt.ApplyDiscountToCart(ctx, &cart)
	if err != nil {
		cart.DiscountResult = &c.DiscountResult{
			DiscountMessage: err.Error(),
		}
	}

	// set discountId
	ds := cart.DiscountResult
	if ds != nil {
		data.DiscountId = ds.DiscountId
	}

	custId := data.UserId
	// decrease total amount based on user's loyalty points
	loyaltyPointsUsed, err := cart.ValidateLoyaltyPoints(custId, upid, data.LoyaltyPoints)
	if loyaltyPointsUsed && err != nil {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

	token := ctx.GetHeader("Authorization")
	var billedTo cust.Payload
	if custId == "" { // will be set on request if loyalty card is used
		// get default customer of the branch
		customer, sc, err := cust.Filter(m.BsonMap{
			"projectId": upid,
			"email":     u.DefaultCustomerEmail,
		}, m.BsonMap{
			"_id":          1,
			"authId":       "a.`authId` AS `email`",
			"firstName":    1,
			"lastName":     1,
			"mobileNumber": 1,
		}, nil)
		if err != nil {
			ctr.ErrorResponse(ctx, sc, err)
			return
		}

		cId := customer.ID
		if cId == "" {
			ctr.InternalServerError(ctx, nil, h.ErrorsMap["CKO400"])
			return
		}

		// TODO: get mobile number for invoice
		// customer.MobileNumber = ""

		billedTo = customer
		data.UserId = cId
	} else {
		customer, err := cust.GetById(custId)
		if err != nil {
			ctr.ErrorResponse(ctx, iris.StatusInternalServerError, err)
			return
		}
		billedTo = customer
	}

	data.ProjectId = upid
	data.BranchId = bid
	data.CreatedBy = uid
	now := time.Now()
	data.OrderDate = now.Format("2006-01-02 15:04:05")

	// get status
	workflow := prj.GetProjectWorkflow(upid, token)
	if workflow == nil {
		ctr.InternalServerError(ctx, nil, h.ErrorsMap["CKO400"])
		return
	}

	adminStatuses := workflow.AdminTranslations
	storefrontStatuses := workflow.StorefrontTranslations
	initialStatus := "order_placed" // default initial status
	finalStatus := "order_complete" // default final status

	// check initial and final order status
	states := workflow.States
	sLen := len(states)
	if sLen > 0 {
		initialStatus = states[0]
		if sLen > 1 {
			finalStatus = states[sLen-1]
		}
	}
	status := data.Status
	if status != o.Draft {
		status = initialStatus
	}
	data.Status = status
	data.StorefrontStatus = storefrontStatuses[status]
	data.AdminStatus = adminStatuses[status]
	data.Workflow = "order-admin" // need to specify now which workflow to use for CMS next statuses

	errCode := data.SetCheckoutPayload(cart, token)
	if errCode != "" {
		ctr.BadRequestError(ctx, nil, h.ErrorsMap[errCode])
		return
	}

	// validate errors
	errs := h.Validate(data, "json")
	if len(errs) > 0 {
		ctr.BadRequestError(ctx, errs, h.ErrorsMap["RSG422"])
		return
	}

	var methodName, tamaraOrderId string
	var totalCash, totalCard, totalInstallment float64
	cardTxnIds := []string{}            // for updating card payments to credited if there are
	transaction := map[string]float64{} // for tracking refundable amounts
	if status != o.Draft {
		// check quantity and stocks
		err = cart.ValidateCheckout()
		if err != nil {
			ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
			return
		}
		totalAmount := data.TotalAmount
		method, _ := opm.FindById(data.PaymentId)
		methodName = strings.ToLower(method.Name)
		switch methodName {
		case o.SplitPayment: // if split payment
			splitPayment := data.SplitPayment
			if len(splitPayment) < 1 {
				ctr.BadRequestError(ctx, nil, h.ErrorsMap["SPP400"])
				return
			}

			var cardTxnMap map[string]*ct.CardTransaction
			cardTxnIds, cardTxnMap = ct.GetMap(cardTxnIds, splitPayment)

			total := 0.0
			cashExists := false
			for i, sp := range splitPayment {
				cash := sp.Cash
				card := sp.Card
				splitPayment[i].Card = "" // make sure empty
				if cash > 0.0 {
					if !cashExists {
						total += cash
						totalCash += cash
						cashExists = true
					} else {
						ctr.BadRequestError(ctx, nil, h.ErrorsMap["SPPCSH400"])
						return
					}
				} else if card != "" {
					cardTxn := cardTxnMap[card]
					// validate type first
					if cardTxn == nil || *cardTxn.TransactionType != ct.Payment {
						errData := h.ErrorsMap["CPYTXN400"]
						ctr.ErrorResponse(ctx, iris.StatusBadRequest, errors.New(errData.Description+" at index "+fmt.Sprint(i)))
						return
					}
					// validate status
					if *cardTxn.Status != ct.Pending {
						errData := h.ErrorsMap["CPYTXN409"]
						ctr.ErrorResponse(ctx, iris.StatusBadRequest, errors.New(errData.Description+" at index "+fmt.Sprint(i)))
						return
					}
					terminalData := cardTxn.Details
					terminalData.ID = card // save id for refund
					txnAmount := o.StringToFloat(terminalData.TransactionAmount)
					total += txnAmount
					totalCard += txnAmount
					transaction[card] += txnAmount // set refundable amount for the card transaction
					splitPayment[i].CardPayment = o.GetSimpleData(*terminalData)
				}
			}

			data.PaymentAmount = total
			data.Metadata = &o.Metadata{
				SplitPayment: splitPayment,
			}
			data.SplitPayment = nil // empty
		case o.CardPayment:
			adminNotes := data.AdminNotes
			if adminNotes == "" {
				ctr.BadRequestError(ctx, nil, h.ErrorsMap["CRDPAY400"])
				return
			}

			terminalData := o.GetTerminalData(adminNotes)
			if terminalData.TransactionNumber == "" { // if invalid terminal data
				ctr.BadRequestError(ctx, nil, h.ErrorsMap["CRDPAY400"])
				return
			}

			// insert card payment transaction with status credited
			ctxn := ct.CardTransaction{
				ProjectId:       upid,
				BranchId:        bid,
				TransactionType: &ct.Payment,
				Status:          &ct.Credited,
				ReferenceNumber: terminalData.TransactionNumber,
				Details:         terminalData,
			}
			ctxn.Insert()
			ctxId := ctxn.ID.(string)
			terminalData.ID = ctxId // save id for reference
			// then save only the needed data for refund
			data.Metadata = &o.Metadata{
				CardPayment: o.GetSimpleData(*terminalData),
			}
			txnAmount := o.StringToFloat(terminalData.TransactionAmount)
			data.AdminNotes = ""           // empty
			data.PaymentAmount = txnAmount // set the payment amount
			totalCard = txnAmount
			transaction[ctxId] += txnAmount // set refundable amount for the card transaction
		case o.Installment:
			ia := data.InstallmentApp
			rid := data.ReferenceId
			if rid == "" {
				ctr.BadRequestError(ctx, nil, h.ErrorsMap["INSAPP400"])
				return
			}
			switch strings.ToLower(ia) {
			case t.SmallCaseName:
				tamaraData, sc, err := t.Get(rid)
				if err != nil {
					ctr.ReturnError(ctx, sc, err, h.ErrorsMap["INSAPP422"])
					return
				}
				ts := tamaraData.Status
				switch ts {
				case t.Captured:
					// get the card transaction to update
					ctxn, sc, err := ct.FindOne(m.BsonMap{
						"projectId":       upid,
						"branchId":        bid,
						"referenceNumber": rid,
					}, m.BsonMap{
						"status":  1,
						"details": 1,
					})
					if err != nil {
						ctr.ReturnError(ctx, sc, err, h.ErrorsMap["INSAPP422"])
						return
					}
					ctxId, ok := ctxn.ID.(string)
					if !ok {
						ctr.ReturnError(ctx, iris.StatusInternalServerError, err, h.ErrorsMap["INSAPP422"])
						return
					}
					if *ctxn.Status != ct.Pending {
						ctr.ReturnError(ctx, iris.StatusConflict, err, h.ErrorsMap["INSAPP409"])
						return
					}

					// then update based on return of get
					temp := *ctxn.Details
					consumer := tamaraData.Consumer
					if consumer != nil {
						temp.CardNumber = consumer.PhoneNumber
					}
					temp.TransactionType = tamaraData.PaymentType // PAY_BY_INSTALMENTS
					installments := tamaraData.Instalments
					if installments != nil {
						temp.ApprovalNumber = fmt.Sprint(*installments) // 4: number of installments
					}
					ctxn.Details = &temp
					ctxn.Status = &ct.Credited // set as creditted now
					ctxn.Update()

					// then save only the needed data for refund
					temp.ID = ctxId // save id for reference
					data.Metadata = &o.Metadata{
						Installment: o.GetInstallmentData(temp),
					}
					txnAmount := o.StringToFloat(temp.TransactionAmount)
					data.AdminNotes = ""           // empty
					data.PaymentAmount = txnAmount // set the payment amount
					totalInstallment = txnAmount
					transaction[ctxId] += txnAmount // set refundable amount for the card transaction
					tamaraOrderId = rid             // set the tamara order id to update
				default:
					ctr.ErrorResponse(ctx, t.StatusCodeMap[ts], errors.New(t.ErrorMessageMap[ts]))
					return
				}
			default:
				ctr.BadRequestError(ctx, nil, h.ErrorsMap["INSAPP400"])
				return
			}
		default:
			totalCash = data.PaymentAmount
		}

		// check if payment amount is less than the cart total amount
		paymentAmount := data.PaymentAmount
		if paymentAmount < totalAmount {
			errData := h.ErrorsMap["IPA400"]
			ctr.ErrorResponse(ctx, iris.StatusBadRequest, errors.New(errData.Description+". Need "+h.Format(h.GetMonetaryValue(totalAmount-paymentAmount), true)+" more."))
			return
		}

		transaction[o.Cash] = paymentAmount // set payment amount as can be refundable as cash
	}

	// process order
	request := data.CheckoutRequest()
	ID := data.ID
	if ID != nil { // if resuming draft order
		// validate order status first
		temp, sc, err := o.FindOne(m.BsonMap{"_id": ID}, m.BsonMap{"_id": 1, "status": 1, "trackingNumber": 1})
		if err != nil {
			ctr.ErrorResponse(ctx, sc, err)
			return
		}
		if temp.ID == nil {
			ctr.BadRequestError(ctx, nil, h.ErrorsMap["ORD409"])
			return
		}
		if temp.Status != o.Draft {
			ctr.BadRequestError(ctx, nil, h.ErrorsMap["RESORD409"])
			return
		}
		if status != o.Draft {
			data.TrackingNumber = temp.GetNewTrackingNumber("ORD-") // update tracking number prefix
		}
		data.UpdatedBy = uid
		request = data.UpdateRequest()
	}
	response, err := ctr.ProcessRequest(ctx, request)
	if err != nil {
		return
	}
	// get order ID as reference of outbound
	cod, err := o.UnmarshalResponse(response)
	if err != nil {
		ctr.InternalServerError(ctx, err, h.ErrorsMap["CKO400"])
		return
	}
	cod.MethodName = hlp.ToTitle(methodName) // for generation of invoice for payment method
	oid := fmt.Sprint(cod.ID)
	ouid := cod.UserId
	totalAmount := cod.TotalAmount

	// creation of order is not successful
	if response.StatusCode != iris.StatusOK {
		ctr.InternalServerError(ctx, err, h.ErrorsMap["CKO400"])
		return
	}

	res := iris.Map{"_id": oid}
	// if order is not draft
	if status != o.Draft { // cart must not be cleared yet for sending receipt
		var wg sync.WaitGroup
		cartItems := cart.Items
		for _, i := range cartItems {
			wg.Add(1)
			go func(wg *sync.WaitGroup, item ci.CartItem) {
				defer wg.Done()
				// move stocks concurrently
				response, err = bs.Move(bs.BranchStockMovement{
					BranchId:  data.BranchId,
					ProductId: item.ProductId,
					VariantId: item.VariantId,
					Movement:  &bs.OutBound,
					Quantity:  item.Quantity,
					Reference: oid,
				})
			}(&wg, i)
		}

		// update order to order complete
		wg.Add(1)
		go func(wg *sync.WaitGroup) {
			defer wg.Done()
			o.UpdateOrderStatus(oid, o.OrderStatusLog{
				Status:           finalStatus,
				AdminStatus:      adminStatuses[finalStatus],
				StorefrontStatus: storefrontStatuses[finalStatus],
				UpdatedBy:        uid,
			})
		}(&wg)

		// set card payments as credited
		wg.Add(1)
		go func(wg *sync.WaitGroup) {
			defer wg.Done()
			if len(cardTxnIds) > 0 {
				ct.SetAsCredited(cardTxnIds)
			}
		}(&wg)

		// record refundable amounts
		wg.Add(1)
		go func(wg *sync.WaitGroup) {
			defer wg.Done()
			(&r.Refundable{
				OrderId:     oid,
				Transaction: transaction,
			}).Insert()
		}(&wg)

		// increase total orders and sales of customer
		wg.Add(1)
		go func(wg *sync.WaitGroup) {
			defer wg.Done()
			(&cust.SalesData{
				CustomerId: ouid,
				Amount:     totalAmount,
				Count:      1,
			}).Update()
		}(&wg)

		// update order reference id of tamara payment
		go func() {
			if tamaraOrderId != "" {
				t.UpdateReferenceId(tamaraOrderId, cod.TrackingNumber)
			}
		}()

		// increase and decrease loyalty points
		// wg.Add(1)
		go func() {
			// defer wg.Done() // remove from waiting since this causes too much processing time
			// get loyalty membership by userid and projectId
			loymem, _, err := lm.FindOne(
				m.BsonMap{
					"userId":    ouid,
					"projectId": upid,
				},
				nil,
			)
			if err == nil && loymem.ID != nil {
				// decrease points based on loyalty points used first
				loyaltyPoints := cod.LoyaltyPoints
				if loyaltyPoints > 0 {
					points := int(loyaltyPoints)
					(lm.LoyaltyPointsLog{
						ProjectId:           upid,
						LoyaltyMembershipId: loymem.ID.(string),
						Points:              &points,
						Movement:            &lm.OutBound,
						ReferenceId:         oid,
					}).Move()
				}

				// then increase points based on active loyalty program
				// get first applicable reward
				rewards, err := lp.GetApplicablePrograms(upid)
				if err != nil {
					return
				}

				redeemReq := lp.RedeemProgramRequest{
					ProjectId: upid,
					UserId:    ouid,
					BranchIds: bid,
					RawAmount: totalAmount,
				}
				for _, reward := range rewards {
					_, err = lp.RedeemReward(ctx, reward.ID.(string), redeemReq)
					if err != nil {
						continue
					}
				}
			}
		}()

		// prepare response data
		wg.Add(1)
		go func(wg *sync.WaitGroup) {
			defer wg.Done()
			// get project data for generating receipt
			project, _ := prj.FindByIdAndToken(token, upid)
			cashier, _, _ := u.FindOne(m.BsonMap{"_id": uid}, m.BsonMap{"firstName": 1, "lastName": 1}, token)

			// need to remap first for easier saving of invoice products
			temp := c.Cart{Items: cartItems}
			temp.RemapItems()
			cartItems = temp.Items // update the cartItems to remapped one
			products := oi.GetReceiptProducts(cartItems)

			vn := project.VatNumber
			ta := cod.TaxAmount
			total := cod.TotalAmount
			res["paymentMethod"] = methodName
			res["items"] = products
			res["total"] = iris.Map{
				o.Cash:          totalCash,
				"card":          totalCard,
				o.Installment:   totalInstallment,
				"change":        h.GetMonetaryValue(data.PaymentAmount - cod.TotalAmount),
				"discount":      cod.DiscountAmount,
				"subtotal":      cod.SubTotal,
				"tax":           ta,
				"total":         total,
				"loyaltyPoints": cod.LoyaltyPoints,
				"payments":      cod.Metadata,
			}
			res["companyName"] = project.CompanyName
			res["nameTranslation"] = project.NameTranslation
			res["addressTranslation"] = project.AddressTranslation
			res["registrationNumber"] = project.RegistrationNumber
			res["vatNumber"] = vn

			// need to transfer processing of invoice here to get the invoice data
			invoiceNumber := project.InvoiceNumber
			address, qrCode := "", ""
			var issueDate time.Time
			branch, _, err := b.FindById(cod.BranchId, token)
			if err == nil {
				branch.AttachBranchLinkedData(token)
				mainCounter, err := dc.Get(token, dc.OrderInvoice) // get main counter first
				if err == nil {
					deviceCounter, err := dc.Get(token, dc.OrderInvoice+o.Separator+user.DeviceId) // then device counter
					if err == nil {
						invoice := oi.Process(cartItems, cod, billedTo, branch, project, mainCounter.Value, deviceCounter.Value)
						invoiceNumber = invoice.TrackingNumber
						issueDate = *invoice.CreatedAt
						qr, err := invoice.GenerateQRCodeV2(user, []string{
							project.CompanyName,
							strconv.FormatFloat(vn, 'f', -1, 64),
							issueDate.Format(oi.InvoiceDateLayout),
							h.Format(total, true),
							h.Format(ta, true),
						})
						project.ClientAddress, _ = prj.GetAddress(upid, token)
						address = project.GetAddressString()
						if err == nil {
							qrCode = qr.Url
							// media, err := invoice.GenerateReceipt(user, project, "PURCHASE ("+strings.ToUpper(methodName)+")", qrCode)
							// if err == nil {
							// 	receiptUrl = media.Url
							// }
							go invoice.GenerateReceiptV2(user, project, cod, "PURCHASE ("+strings.ToUpper(methodName)+")", qrCode)

							// generate and report to zatca
							go invoice.Report(user, billedTo.GetFullName(), branch, project)
						}
					}
				}
			}
			res["invoiceIssueDate"] = issueDate
			res["invoiceNumber"] = invoiceNumber
			res["address"] = address
			res["qrCode"] = qrCode
			// res["receiptUrl"] = receiptUrl
			// res["logo"] = project.LogoUrl
			res["logo"] = hlp.GetProjectLogo(project)
			res["cashier"] = cashier.FirstName + " " + cashier.LastName
		}(&wg)

		wg.Wait()
	}

	// clear cart already
	cart.ClearItems()
	ctr.SuccessResponse(ctx, res)
}

// @Summary Payment Dropdown
// @Description get payment information
// @Accept		json
// @Produce		json
// @Success 200 {object}	response			    "success"
// @Router /checkout/payments [get]
func Payments(ctx iris.Context) {
	user := ctx.Values().Get("user").(u.Payload)

	filter := opm.OfflinePaymentMethod{}
	// Get Request Query
	err := ctx.ReadQuery(&filter)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

	// set projectId from token
	filter.ProjectId = user.ProjectId
	// filter.BranchIds = user.GetBranchesStringArray()
	filter.Status = "ACTIVE"

	sp := h.SortPagination{}
	err = ctx.ReadQuery(&sp)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

	data, sc, err := opm.List(filter, &sp)
	if err != nil {
		ctr.ErrorResponse(ctx, sc, err)
		return
	}

	permissions := ctx.Values().Get("permissions").(map[string]p.PermissionModule)
	if len(permissions) > 0 {
		// if unprocessed payments create is not allowed, return cash only
		if perm, ok := permissions["unprocessed payments"]; ok && !h.IsOne(perm.Create) {
			for _, a := range data {
				if strings.ToLower(a.Name) == o.Cash {
					data = []opm.OfflinePaymentMethod{
						a,
					}
					break
				}
			}
		}
	}

	ctr.SuccessResponse(ctx, m.Model{Data: data})
}

// @Summary Compute Cart Items
// @Description compute product cart items total price and taxes
// @Accept		json
// @Produce		json
// @Success 200 {object}	response			    "success"
// @Failure 400 {object}  	common.ErrorResponse 	"bad request error"
// @Failure 422 {object}  	common.ErrorResponse 	"unprocessable entity error"
// @Failure 500 {object}  	common.ErrorResponse 	"error"
// @Router /checkout/compute-price [post]
func ComputePrice(ctx iris.Context) {
	data := co.ComputeProductPayload{}
	err := ctx.ReadJSON(&data)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

	user := ctx.Values().Get("user").(u.Payload)
	// set project id
	data.ProjectId = user.ProjectId
	// validate errors
	errors := h.Validate(data, "json")
	if len(errors) > 0 {
		ctr.BadRequestError(ctx, errors, h.ErrorsMap["RSG422"])
		return
	}

	result, sc, _ := ci.FindMany(m.BsonMap{
		"cartId":   data.CartId,
		"branchId": data.BranchId,
	}, nil, &h.SortPagination{
		Limit: 99999,
	})

	// if cart id is not found
	if sc != 200 || len(result) == 0 {
		ctr.InternalServerError(ctx, err, h.ErrorsMap["CRT404"])
		return
	}

	cpsp := &co.ComputeProductSummary{
		BranchId:      data.BranchId,
		PaymentAmount: data.PaymentAmount,
	}

	for _, p := range result {
		cpsp.ProductDetails = append(cpsp.ProductDetails, co.ProductDetail{
			ProductId: p.ProductId,
			Quantity:  *p.Quantity,
		})
	}

	request := cpsp.ComputeProductSummaryRequest(ctx)
	response, err := ctr.ProcessRequest(ctx, request)

	if response.StatusCode != 200 {
		ctr.BadRequestError(ctx, nil, h.ErrorsMap[response.Message])
		return
	}

	if err != nil {
		ctr.InternalServerError(ctx, err, h.ErrorsMap["CRT400"])
		return
	}

	ctr.SuccessResponse(ctx, response.Data)
}

func GetLoyaltyMembership(ctx iris.Context) {
	user := ctx.Values().Get("user").(u.Payload)
	token := ctx.GetHeader("Authorization")

	pid := user.ProjectId
	mobileNumber := ctx.URLParam("mobileNumber")
	if mobileNumber != "" && !strings.HasPrefix(mobileNumber, "+") {
		mobileNumber = "+" + strings.Trim(mobileNumber, " ")
		mobileNumber = u.TrimMobile(mobileNumber)
	}
	// get contacts if existing
	arr, sc, err := con.FindMany(
		m.BsonMap{
			"contactValue": mobileNumber,
			"projectId":    pid,
			"contactType":  "mobile",
			// "model":        "customer",
		},
		m.BsonMap{
			"_id":         1,
			"model":       1,
			"referenceId": 1,
		},
		&h.SortPagination{
			Limit:     10,
			SortOrder: "asc",
		},
		token,
	)
	if err != nil {
		ctr.ErrorResponse(ctx, sc, err)
		return
	}

	var uc, cc *con.Contact
	temp := con.Contact{}
	// look for contact with model customer and user first
	for i, a := range arr {
		switch a.Model {
		case "user":
			uc = &arr[i]
		case "customer":
			cc = &arr[i]
		}
	}

	// if customer contact found
	if cc != nil {
		temp = *cc
	}

	// if no customer contact is found, get the returned user contact if any
	if temp.ID == nil && uc != nil {
		temp = *uc
	}

	loymem := lm.LoyaltyMembership{}
	customer := cust.Payload{}
	createLoyMem := true
	bvar := false
	// if contact exists, get user by referceid
	if temp.ID != nil {
		// if user account, create customer account based on user account
		if temp.Model == "user" {
			// get user data first
			tempUser, err := u.GetUserById(ctx, temp.ReferenceId, true)
			if err != nil {
				ctr.ErrorResponse(ctx, iris.StatusInternalServerError, err)
				return
			}
			customer = cust.Payload{
				Status:          "ACTIVE",
				FirstName:       tempUser.FirstName,
				LastName:        tempUser.LastName,
				Email:           tempUser.Email,
				MobileNumber:    tempUser.MobileNumber,
				GoogleEmail:     &bvar,
				ModifiedByEmail: user.Email,
				ProjectId:       pid,
			}
			customer.Insert()
		} else {
			uid := temp.ReferenceId
			// get loyalty membership by userid and projectId
			loymem, sc, err = lm.FindOne(
				m.BsonMap{
					"userId":    uid,
					"projectId": pid,
				},
				nil,
			)
			if err != nil {
				ctr.ErrorResponse(ctx, sc, err)
				return
			}

			// check whether the user exists
			customer, err = cust.GetById(uid)
			if err != nil {
				ctr.ErrorResponse(ctx, sc, err)
				return
			}

			// if customer exists
			if customer.ID != "" {
				// remove createdAt
				customer.CreatedAt = nil
			}

			// if lm exists, do not create loyalty membership
			if loymem.ID != nil {
				createLoyMem = false
			}
		}
	} else { // if contact does NOT exists,
		// create customer data using mobile number
		// get counter for customers
		counter, err := dc.Get(token, dc.Customer)
		if err != nil {
			ctr.ErrorResponse(ctx, iris.StatusInternalServerError, err)
			return
		}

		customer = cust.Payload{
			Status:          "ACTIVE",
			FirstName:       "Customer",
			LastName:        counter.GetStringValue(),
			Email:           mobileNumber,
			MobileNumber:    mobileNumber,
			GoogleEmail:     &bvar,
			ModifiedByEmail: user.Email,
			ProjectId:       pid,
		}
		customer.Insert()
	}

	if customer.ID == "" {
		ctr.ReturnError(ctx, sc, err, h.GetError("USRLNK404"))
		return
	}

	if createLoyMem {
		counter, err := dc.Get(token, dc.LoyaltyMembership)
		if err != nil {
			ctr.ErrorResponse(ctx, iris.StatusInternalServerError, err)
			return
		}
		pts := 0
		loymem = lm.LoyaltyMembership{
			UserId:       customer.ID,
			ProjectId:    pid,
			MembershipId: counter.GetStringValue(),
			Status:       "ACTIVE",
			Points:       &pts,
		}
		loymem.Insert()
	}

	// return only needed data
	ctr.SuccessResponse(ctx, lm.LoyaltyMembership{
		FullName:     customer.FirstName + " " + customer.LastName,
		MobileNumber: mobileNumber,
		MembershipId: loymem.MembershipId,
		Points:       loymem.Points,
		UserId:       loymem.UserId,
		CreatedAt:    customer.CreatedAt,
	})
}
