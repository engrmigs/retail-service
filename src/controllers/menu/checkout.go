package menu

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
	crt "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/menu_cart"
	hlp "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/helpers"
	b "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/branch"
	bs "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/branch_stock"
	ct "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/card_transaction"
	c "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/cart"
	cust "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/customer"
	dc "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/data_counter"
	ko "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/kitchen_order"
	lm "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/loyalty_membership"
	lp "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/loyalty_program"
	md "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/media"
	mci "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/menu_cart_item"
	opm "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/offline_payment_method"
	o "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/order"
	oi "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/order_invoice"
	ot "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/order_type"
	prj "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/project"
	r "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/refundable"
	t "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/tamara"
	u "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/user"
)

func ProcessPayment(ctx iris.Context, data *o.CheckoutOrder, projectId, branchId string) (methodName, tamaraOrderId string, totalCash, totalCard, totalInstallment float64, cardTxnIds []string, transaction map[string]float64, success bool) {
	cardTxnIds = []string{}            // for updating card payments to credited if there are
	transaction = map[string]float64{} // for tracking refundable amounts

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
			ProjectId:       projectId,
			BranchId:        branchId,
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
					"projectId":       projectId,
					"branchId":        branchId,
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

	success = true // set success flag to true, since default is false

	return
}

func ProcessReceipt(invoice oi.OrderInvoice, cod o.Order, user u.Payload, project prj.Project, total, taxAmount float64, token, methodName string) (address, qrCode string) {
	issueDate := *invoice.CreatedAt
	vn := project.VatNumber
	qr, err := invoice.GenerateQRCodeV2(user, []string{
		project.CompanyName,
		strconv.FormatFloat(vn, 'f', -1, 64),
		issueDate.Format(oi.InvoiceDateLayout),
		h.Format(total, true),
		h.Format(taxAmount, true),
	})
	project.ClientAddress, _ = prj.GetAddress(project.ID.(string), token)
	address = project.GetAddressString()
	if err == nil {
		qrCode = qr.Url
		go func() {
			// need to manipulate invoice menu data to adjust to product data for generation of receipt
			invoice.Products = oi.Remap(invoice.Products)
			invoice.GenerateReceiptV2(user, project, cod, "PURCHASE ("+strings.ToUpper(methodName)+")", qrCode)
		}()

		go func() {
			branch, _, err := b.FindById(invoice.BranchId, token)
			if err == nil {
				branch.AttachBranchLinkedData(token)
				// generate and report to zatca
				invoice.Report(user, invoice.BilledTo, branch, project)
			}
		}()
	}

	return
}

// @Summary Menu Cart Checkout
// @Description create an order record
// @Accept		json
// @Produce		json
// @Success 200 {object}	response			    "success"
// @Failure 400 {object}  	common.ErrorResponse 	"bad request error"
// @Failure 500 {object}  	common.ErrorResponse 	"error"
// @Router /menus/checkout [post]
func Checkout(ctx iris.Context) {
	// get cart first with custom product projection
	cart, sc, err := crt.GetUserCart(ctx, true, true)
	if err != nil {
		ctr.ErrorResponse(ctx, sc, err)
		return
	}
	if len(cart.MenuItems) == 0 {
		ctr.BadRequestError(ctx, nil, h.ErrorsMap["CRT409"])
		return
	}
	// get summary
	cart.ComputeMenuSummary()

	// check products if existing under project
	user := ctx.Values().Get("user").(u.Payload)
	upid := user.ProjectId
	uid := user.ID
	bid := cart.BranchId
	cart.ProjectId = upid
	tableId := user.TableId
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

	// if request is from qr code, override table id
	if tableId != "" {
		data.TableId = tableId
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
	_ = billedTo

	data.ProjectId = upid
	data.BranchId = bid
	data.CreatedBy = uid
	now := time.Now()
	data.OrderDate = now.Format("2006-01-02 15:04:05")

	// get order type
	otid := data.OrderTypeId
	if otid == "" {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, errors.New("order type is required"))
		return
	}

	orderType, sc, err := ot.FindOne(m.BsonMap{"_id": otid}, nil)
	if err != nil {
		ctr.ErrorResponse(ctx, sc, err)
		return
	}
	otname := strings.ToLower(orderType.Name)
	if !ot.AcceptedOrderTypes[otname] {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, errors.New("invalid order type"))
		return
	}
	process := strings.ReplaceAll(otname, " ", "-")

	// get status
	workflow := prj.GetProjectWorkflow(upid, token, process)
	if workflow == nil {
		ctr.InternalServerError(ctx, nil, h.ErrorsMap["WRKFLW500"])
		return
	}

	adminStatuses := workflow.AdminTranslations
	storefrontStatuses := workflow.StorefrontTranslations
	finalStatus := "new_order" // default final status

	// status from request must be payment_received or new_order only
	status := data.Status
	if status == "" {
		status = o.PaymentReceived // set default
	}
	if !o.AcceptedInitialStatus[status] {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, errors.New("invalid order status"))
		return
	}

	data.Status = status
	data.StorefrontStatus = storefrontStatuses[status]
	data.AdminStatus = adminStatuses[status]
	data.Workflow = process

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

	// check quantity and stocks
	err = cart.ValidateMenuCheckout()
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

	var methodName, tamaraOrderId string
	var totalCash, totalCard, totalInstallment float64
	cardTxnIds := []string{}            // for updating card payments to credited if there are
	transaction := map[string]float64{} // for tracking refundable amounts

	switch status {
	case o.PaymentReceived:
		success := true
		methodName, tamaraOrderId, totalCash, totalCard, totalInstallment, cardTxnIds, transaction, success = ProcessPayment(ctx, &data, upid, bid)
		if !success {
			return
		}
	case o.Draft:
		data.Metadata = &o.Metadata{
			KitchenOrder: &ko.KitchenOrder{
				TableId:     data.TableId,
				OrderTypeId: data.OrderTypeId,
				WaiterId:    data.WaiterId,
				CustomerId:  uid, // temp user id actually with prefix website- or kiosk- to be used for tracking
			},
		}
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

	res := iris.Map{
		"_id": oid,
	}

	if status != o.Draft {
		var wg sync.WaitGroup
		cartItems := cart.MenuItems
		products := oi.GetInvoiceMenus(cartItems, false)
		products = oi.Remap(products)
		for _, i := range cartItems {
			wg.Add(1)
			// move stocks concurrently
			go func(wg *sync.WaitGroup, i mci.MenuCartItem) {
				defer wg.Done()

				menu := i.Menu
				if menu != nil {
					productsQuantity, _, _ := c.GetProductsQuantity(*menu, i, map[string]string{}, map[string]int{}, map[string]int{}, nil)
					for k, v := range productsQuantity {
						arr := strings.Split(k, c.Separator)
						if len(arr) > 0 {
							productId := arr[0]
							variantId := ""
							if len(arr) > 1 {
								variantId = arr[1]
							}
							response, err = bs.Move(bs.BranchStockMovement{
								BranchId:  data.BranchId,
								ProductId: productId,
								VariantId: variantId,
								Movement:  &bs.OutBound,
								Quantity:  &v,
								Reference: oid,
							})
						}
					}
				}
			}(&wg, i)
		}

		// update order to new_order
		wg.Add(1)
		go func(wg *sync.WaitGroup) {
			defer wg.Done()
			if status != o.NewOrder {
				o.UpdateOrderStatus(oid, o.OrderStatusLog{
					Status:           finalStatus,
					AdminStatus:      adminStatuses[finalStatus],
					StorefrontStatus: storefrontStatuses[finalStatus],
					UpdatedBy:        uid,
				})
			}
		}(&wg)

		// generate kitchen order
		wg.Add(1)
		go func(wg *sync.WaitGroup) {
			defer wg.Done()
			items := []ko.Item{}
			for idx, i := range cartItems {
				menu := i.Menu
				if menu != nil {
					item := ko.Item{
						ID:              menu.ID,
						Name:            menu.Name,
						PreparationTime: h.GetMonetaryValue(menu.PreparationTime),
						Sku:             menu.Sku,
						Status:          finalStatus,                // set also
						DisplayStatus:   adminStatuses[finalStatus], // set also
						Quantity:        h.Int(i.Quantity),
						Price:           menu.Price,
						TotalPrice:      i.TotalPrice,
						SumPrice:        products[idx].SumPrice,
						Recipes:         ko.GetRecipeItems(menu.Recipes),
						RelatedRecipes:  ko.GetRecipeItems(i.RelatedRecipes),
					}
					items = append(items, item)
				}
			}
			(&ko.KitchenOrder{
				ProjectId:     cod.ProjectId,
				BranchId:      cod.BranchId,
				Status:        finalStatus,                // set to new_order
				DisplayStatus: adminStatuses[finalStatus], // set to new_order
				OrderId:       oid,
				OrderTypeId:   data.OrderTypeId,
				TableId:       data.TableId,
				WaiterId:      data.WaiterId,
				CustomerId:    custId,
				Items:         items,
				Workflow:      process,
			}).Insert()
		}(&wg)

		// process invoice
		wg.Add(1)
		go func(wg *sync.WaitGroup) {
			defer wg.Done()
			// get project data for generating receipt
			project, _ := prj.FindByIdAndToken(token, upid)
			cashier, _, _ := u.FindOne(m.BsonMap{"_id": uid}, m.BsonMap{"firstName": 1, "lastName": 1}, token)

			vn := project.VatNumber
			ta := cod.TaxAmount
			total := cod.TotalAmount
			// if payment later, do not prepare response yet
			if status == o.PaymentReceived {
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
			}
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
						// if payment later, do not process receipt yet but process invoice already for viewing order in ECR and CMS
						// generated invoice will be deleted later once payment is received
						invoice := oi.ProcessMenu(cartItems, cod, billedTo, branch, project, mainCounter.Value, deviceCounter.Value)
						if status == o.PaymentReceived {
							invoiceNumber = invoice.TrackingNumber
							issueDate = *invoice.CreatedAt
							address, qrCode = ProcessReceipt(invoice, cod, user, project, total, ta, token, methodName)
						}
					}
				}
			}

			// if payment later, do not prepare response yet
			if status == o.PaymentReceived {
				res["invoiceIssueDate"] = issueDate
				res["invoiceNumber"] = invoiceNumber
				res["address"] = address
				res["qrCode"] = qrCode
				// res["receiptUrl"] = receiptUrl
				// res["logo"] = project.LogoUrl
				res["logo"] = hlp.GetProjectLogo(project)
				res["cashier"] = cashier.FirstName + " " + cashier.LastName
			}
		}(&wg)

		// if order is not draft
		if status == o.PaymentReceived { // cart must not be cleared yet for sending receipt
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

			// set card payments as credited
			wg.Add(1)
			go func(wg *sync.WaitGroup) {
				defer wg.Done()
				if len(cardTxnIds) > 0 {
					ct.SetAsCredited(cardTxnIds)
				}
			}(&wg)

			// record discount usage
			wg.Add(1)
			go func(wg *sync.WaitGroup) {
				defer wg.Done()
				discountId := cod.DiscountId
				if discountId != "" {
					o.RecordDiscountUsage(cod)
				}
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
		}

		wg.Wait()
	} else { // if draft order, generate qr code for scanning purpose
		tn := cod.TrackingNumber
		res["trackingNumber"] = tn
		media, err := md.GenerateQRCode(m.BsonMap{
			"user":     user,
			"raw":      "redirect::/transactions/" + oid,
			"filename": tn + ":qr",
		})
		if err == nil {
			res["qrCode"] = media.Url
		}
	}

	// clear cart already
	cart.ClearMenuItems()
	ctr.SuccessResponse(ctx, res)
}
