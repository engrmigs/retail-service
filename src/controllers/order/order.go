package order

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/kataras/iris/v12"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"

	c "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers"
	crtctr "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/cart"
	mnctr "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/menu"
	mcctr "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers/menu_cart"
	hlp "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/helpers"
	bs "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/branch_stock"
	ct "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/card_transaction"
	crt "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/cart"
	cust "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/customer"
	lm "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/loyalty_membership"
	lp "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/loyalty_program"
	mn "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/menu"
	mci "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/menu_cart_item"
	opm "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/offline_payment_method"
	o "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/order"
	oi "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/order_invoice"
	ot "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/order_type"
	prm "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/permission"
	p "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/product"
	prj "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/project"
	r "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/refundable"
	rp "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/related_product"
	tbl "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/table"
	t "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/tamara"
	u "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/user"
)

const (
	module = "orders"
)

var conflictErrorCode = map[string]string{
	"cancelled_seller":        "CALORD409",
	"refunded":                "REFORD409",
	"order_complete_returned": "RETORD409",
}

func Forward(ctx iris.Context) {
	ctx.Params().Set("module", module)
	c.ForwardRequest(ctx)
}

func getResponseData(data o.Order, status string, products, unavailableProducts []o.ProductDetail) o.Order {
	ID := data.ID.(string)
	total := data.TotalAmount

	paymentMethod := ""
	paymentId := data.PaymentId
	if paymentId != "" {
		op, _ := opm.FindById(paymentId)
		paymentMethod = op.Name
	}

	rrn, cardNumber, cardType := "", "", ""
	var table tbl.Table
	var orderType ot.OrderType
	rsp := []interface{}{}
	ra := 0.0
	pr := []o.ProductDetail{}
	metadata := data.Metadata
	if metadata != nil {
		cardPayment := metadata.CardPayment
		if cardPayment != nil {
			if o.ForRefund[status] {
				rrn = cardPayment.TransactionNumber + cardPayment.Date
			}
			cardNumber = cardPayment.CardNumber
			cardType = cardPayment.CardType
		}
		parentId := data.ParentId
		splitPayment := metadata.SplitPayment
		if len(splitPayment) > 0 && o.ForRefund[status] {
			// get card refunds first
			for _, s := range splitPayment {
				cardRefund := s.CardRefund
				if cardRefund != nil {
					amount := o.StringToFloat(cardRefund.TransactionAmount)
					ra += amount
					total -= amount // deduct refunded amount on total
				}
			}
			cashIndex := -1
			if parentId == "" {
				parentId = ID
			}
			// get refundable amounts
			ref, _, _ := r.FindOne(m.BsonMap{"orderId": parentId}, nil)
			transaction := ref.Transaction
			// reduce the card refunds
			if len(transaction) > 0 {
				cardAmount := 0.0
				for i, s := range splitPayment {
					cash := s.Cash
					card := s.CardPayment
					if cash != 0.0 {
						cashIndex = i
					} else if card != nil {
						allowedAmount := transaction[card.ID]
						amount := allowedAmount
						if amount != 0 { // if there is left to be refunded
							s.CardPayment.TransactionNumber += card.Date
							// empty since not needed
							s.CardPayment.Date = ""
							s.CardPayment.ApprovalNumber = ""
							s.CardPayment.TransactionAmount = ""
							if allowedAmount > total {
								amount = total
							}
							cardAmount += amount
							s.CardPayment.TotalAmount = amount
							rsp = append(rsp, s)
						}
					}
				}

				leftAmount := total - cardAmount
				if cashIndex > -1 && leftAmount > 0 {
					rsp = append(rsp, m.BsonMap{
						o.Cash: leftAmount,
					})
				}
			}
		}
		productReplacement := metadata.ProductReplacement
		for _, p := range productReplacement {
			tp := p.TotalPrice
			ra += tp
			pr = append(pr, o.ProductDetail{
				ImageUrl:           p.ImageUrl,
				Price:              p.Price,
				Quantity:           p.Quantity,
				ProductName:        p.Name,
				VariantName:        p.VariantName,
				TotalPrice:         tp,
				Translation:        p.Translation,
				VariantTranslation: p.VariantTranslation,
			})
		}
		kitchenOrder := metadata.KitchenOrder
		if kitchenOrder != nil {
			table, _, _ = tbl.FindOne(m.BsonMap{"_id": kitchenOrder.TableId}, m.BsonMap{"_id": 1, "name": 1})
			orderType, _, _ = ot.FindOne(m.BsonMap{"_id": kitchenOrder.OrderTypeId}, m.BsonMap{"_id": 1, "name": 1})
		}
	}
	if o.Refunded[status] && metadata == nil { // meaning refunded as cash
		ra = total
	}

	return o.Order{
		ID:                  ID,
		TrackingNumber:      data.TrackingNumber,
		ProductDetails:      products,
		Status:              data.Status,
		AdminStatus:         data.AdminStatus,
		Reason:              data.Reason,
		SubTotal:            data.SubTotal,
		TaxAmount:           data.TaxAmount,
		DiscountAmount:      data.DiscountAmount,
		ShippingAmount:      data.ShippingAmount,
		RefundedAmount:      ra,
		TotalAmount:         total,
		LoyaltyPoints:       data.LoyaltyPoints,
		DiscountId:          data.DiscountId,
		PaymentId:           paymentMethod,
		TransactionNumber:   rrn,
		CardNumber:          cardNumber,
		CardType:            cardType,
		SplitPayment:        rsp,
		OrderDate:           data.OrderDate,
		ProductReplacement:  pr,
		UnavailableProducts: unavailableProducts,
		Table:               &table,
		OrderType:           &orderType,
	}
}

func getOrderedProducts(invoiceProducts []oi.InvoiceProductDetails, productDetails []o.ProductDetail, productMap map[string]p.Product, priceModMap map[string]*rp.CustomPrice) (products []o.ProductDetail) {
	if len(invoiceProducts) > 0 {
		for _, p := range invoiceProducts {
			prod := o.ProductDetail{
				ImageUrl:           p.ImageUrl,
				Price:              p.Price,
				Quantity:           int(p.Quantity),
				ProductName:        p.ProductName,
				VariantName:        p.VariantName,
				Sku:                p.Sku,
				TotalPrice:         p.TotalPrice,
				Translation:        p.Translation,
				VariantTranslation: p.VariantTranslation,
				Returnable:         p.Returnable,
				SumPrice:           p.SumPrice,
				Children:           getOrderedProducts(p.Children, productDetails, productMap, priceModMap),
			}

			products = append(products, prod)
		}
	} else {
		for _, item := range productDetails {
			prodid := item.ProductId
			varid := item.VariantId
			product := crt.GetCorespondingProduct(productMap, prodid, varid, false)
			if product.ID != nil {
				quantity := item.Quantity
				ipd := oi.SetProduct(product, prodid, varid, float64(quantity))

				prod := o.ProductDetail{
					ImageUrl:           ipd.ImageUrl,
					Price:              ipd.Price,
					Quantity:           quantity,
					ProductName:        ipd.ProductName,
					VariantName:        ipd.VariantName,
					TotalPrice:         ipd.TotalPrice,
					Translation:        product.Translation,
					VariantTranslation: ipd.VariantTranslation,
					ProductId:          ipd.ProductId,
					VariantId:          ipd.VariantId,
					Children:           getOrderedProducts(invoiceProducts, item.Children, productMap, priceModMap),
					Status:             product.Status,
					RelatedProductId:   item.RelatedProductId,
				}
				rpid := item.RelatedProductId
				if rpid != "" {
					price := 0.0
					cp := priceModMap[rpid]
					if cp != nil {
						price = cp.Price
					}
					prod.Price = price
					prod.TotalPrice = h.GetMonetaryValue(price * float64(quantity))
				}

				products = append(products, prod)
			}
		}
	}

	return products
}

func show(ctx iris.Context) (data o.Order, status string, products, unavailableProducts []o.ProductDetail, invoice oi.OrderInvoice, success bool) {
	ID := ctx.Params().Get("ID")
	ctx.Params().Set("module", module)

	// if paying order, get body first
	body, err := ctx.GetBody()
	if err != nil {
		c.ErrorResponse(ctx, iris.StatusInternalServerError, err)
		return
	}

	request := c.GetRequest(ctx)

	// trim the /resume
	request.Uri = strings.ReplaceAll(strings.ReplaceAll(request.Uri, "/resume", ""), "/pay", "")
	request.Method = iris.MethodGet // force get

	response, err := c.ProcessRequest(ctx, request)
	if err != nil {
		return
	}

	ctx.Request().Body = io.NopCloser(bytes.NewBuffer(body))
	ctx.Request().Header.Set("Content-Length", strconv.Itoa(len(body)))

	data, err = o.UnmarshalResponse(response)
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}

	if data.ID == nil {
		c.BadRequestError(ctx, nil)
		return
	}

	status = data.Status

	// validate the status filter based on permission
	permissions := ctx.Values().Get("permissions").(map[string]prm.PermissionModule)
	if len(permissions) > 0 {
		if o.TransactionsStatus[status] {
			if perm, ok := permissions["transactions"]; ok {
				if !h.IsOne(perm.Read) {
					c.ConflictError(ctx, h.GetError("PRM409"))
					return
				}
			} else {
				c.ConflictError(ctx, h.GetError("PRM409"))
				return
			}
		} else if o.ReturnsStatus[status] {
			if perm, ok := permissions["returns"]; ok {
				if !h.IsOne(perm.Read) {
					c.ConflictError(ctx, h.GetError("PRM409"))
					return
				}
			} else {
				c.ConflictError(ctx, h.GetError("PRM409"))
				return
			}
		}
	} else {
		c.ConflictError(ctx, h.GetError("PRM409"))
		return
	}

	pid := data.ProjectId
	bid := data.BranchId
	workflow := data.Workflow

	// get ordered products
	if o.Incomplete[status] {
		// get actual product from product service
		pids := []string{}
		rpids := []string{}
		mnids := []string{}
		productDetails := data.ProductDetails
		for _, i := range productDetails {
			pids = append(pids, i.ProductId)
			mnids = append(mnids, i.MenuId)
			for _, j := range i.Children { // get also the children product data
				pids = append(pids, j.ProductId)
				rpids = append(rpids, j.RelatedProductId)
			}
		}
		if o.RestaurantWorkflow[workflow] && len(mnids) > 0 {
			// make use of menu cart item to get the menu details
			cart := crt.Cart{
				ProjectId: pid,
				BranchId:  bid,
			}
			items := []mci.MenuCartItem{}
			for _, i := range productDetails {
				rrs := []mn.Recipe{}
				crs := []mn.Recipe{}
				for _, j := range i.RelatedRecipes { // get also the related recipes
					rrs = append(rrs, mn.Recipe{
						ID:        j.RecipeId,
						VariantId: j.VariantId,
						Quantity:  &j.Quantity,
					})
				}
				for _, j := range i.CustomRecipes { // get also the related recipes
					crs = append(crs, mn.Recipe{
						ID:        j.RecipeId,
						VariantId: j.VariantId,
						Quantity:  &j.Quantity,
					})
				}
				items = append(items, mci.MenuCartItem{
					MenuId:         i.MenuId,
					RelatedRecipes: rrs,
					CustomRecipes:  crs,
				})
			}
			cart.GetMenuItemsOnly(mnids, items, nil, true, true)
			// then transform to invoice product details for viewing
			arr := oi.Remap(oi.GetInvoiceMenus(cart.MenuItems, true))
			h.Copy(arr, &products)
		} else if len(pids) > 0 {
			// attach all product data
			productMap, err := p.FindProductsWithCompleteData(bid, pids, nil)
			if err != nil {
				c.InternalServerError(ctx, err)
				return
			}

			priceModMap := map[string]*rp.CustomPrice{}
			if len(pids) > 0 {
				// get all related products custom price for all main cart item products
				relatedProducts, sc, err := rp.FindMany(
					m.BsonMap{
						"_id": m.BsonMap{"$in": rpids},
					},
					m.BsonMap{
						"customPrice": 1,
						"status":      1,
					},
					&h.SortPagination{Limit: 99999},
				)
				if err == nil && sc == iris.StatusOK {
					for _, rp := range relatedProducts {
						if rp.Status == "ACTIVE" {
							cp := rp.CustomPrice
							if cp != nil {
								priceModMap[rp.ID.(string)] = cp
							}
						}
					}
				}
			}

			arr := getOrderedProducts(nil, productDetails, productMap, priceModMap)
			for _, a := range arr {
				if a.Status == "INACTIVE" {
					unavailableProducts = append(unavailableProducts, a)
				} else {
					products = append(products, a)
				}
			}
		}
	} else {
		// create map to check if product is already returned
		productsReturnedReprocessed, sc, err := getProductsReturnedReprocessed(&data)
		if err != nil {
			c.ErrorResponse(ctx, sc, err)
			return
		}

		// get the ordered products details from invoice
		invoice, sc, err = oi.FindOne(m.BsonMap{
			"projectId": pid,
			"branchId":  bid,
			"orderId":   ID,
		}, m.BsonMap{
			"_id":           1,
			"products":      1,
			"branchDetails": 1, // for /pay
		})
		if err != nil {
			c.ErrorResponse(ctx, sc, err)
			return
		}
		if o.RestaurantWorkflow[workflow] { // meaning restaurant transaction
			arr := oi.Remap(invoice.Products)
			h.Copy(arr, &products)
		} else {
			products = getOrderedProducts(invoice.Products, nil, nil, nil)
			for i, p := range invoice.Products {
				reprocessable := true
				returnable := false // default return allowable is false
				if o.Completed[status] {
					pr := productsReturnedReprocessed[p.GetKey()]
					if pr != nil {
						pr.ComputeProductTotalPrice()
						p.ComputeProductTotalPrice()
						if pr.SumPrice == p.SumPrice { // meaning returned, since if reprocessed it will be different: 06-09 disregard
							products[i].ReturnData = &o.ReturnData{
								TrackingNumber: pr.TrackingNumber,
								Quantity:       pr.Quantity,
								TotalPrice:     pr.TotalPrice,
								Date:           pr.CreatedAt,
							}
						}
						reprocessable = false // always set as no more reprocessable
						products[i].Returnable = &returnable
					} else {
						// check if returnable
						returnable, _ = oi.ValidateReturnable(p, data)
						products[i].Returnable = &returnable
					}
					products[i].Reprocessable = &reprocessable
				}
			}
		}
	}

	success = true // set the flag to true to continue processing

	return
}

func Show(ctx iris.Context) {
	data, status, products, unavailableProducts, _, success := show(ctx)
	if !success {
		return
	}
	// return only needed fields
	c.SuccessResponse(ctx, getResponseData(data, status, products, unavailableProducts))
}

func Resume(ctx iris.Context) {
	ord, status, products, _, _, success := show(ctx)
	if !success {
		return
	}
	if status != o.Draft {
		c.BadRequestError(ctx, nil, h.ErrorsMap["RESORD409"])
		return
	}

	if o.RestaurantWorkflow[ord.Workflow] { // meaning restaurant transaction
		cart, sc, err := mcctr.GetUserCart(ctx, false)
		if err != nil {
			c.ErrorResponse(ctx, sc, err)
			return
		}

		sc, err = cart.ClearMenuItems()
		if err != nil {
			c.ErrorResponse(ctx, sc, err)
			return
		}

		for _, prod := range ord.ProductDetails {
			// add to cart each
			data := o.ConvertToMenuCartItem(prod)
			temp, _, _, _, _ := mcctr.ProceedProcess(ctx, data)
			if temp == nil { // if there is error on adding to cart, just continue
				continue
			}
		}
	} else {
		cart, sc, err := crtctr.GetUserCart(ctx, false)
		if err != nil {
			c.ErrorResponse(ctx, sc, err)
			return
		}

		sc, err = cart.ClearItems()
		if err != nil {
			c.ErrorResponse(ctx, sc, err)
			return
		}

		for _, prod := range products {
			// add to cart each
			data := o.ConvertToCartItem(prod)
			for _, child := range prod.Children {
				data.Children = append(data.Children, o.ConvertToCartItem(child))
			}

			temp, _, _, _, _ := crtctr.ProceedProcess(ctx, data)
			if temp == nil { // if there is error on adding to cart, just continue
				continue
			}
		}
	}

	c.SuccessResponse(ctx, o.Order{ID: ord.ID})
}

func getProductsReturnedReprocessed(data *o.Order) (productsReturnedReprocessed map[string]*oi.InvoiceProductDetails, statusCode int, err error) {
	productsReturnedReprocessed = map[string]*oi.InvoiceProductDetails{} // initialize
	if o.Completed[data.Status] {
		pid := data.ProjectId
		bid := data.BranchId

		// check if there are already returned / reprocessed orders
		ros, _, sc, err := o.FindMany(m.BsonMap{
			"projectId": pid,
			"branchId":  bid,
			"parentId":  data.ID,
		}, m.BsonMap{
			"_id":            1,
			"createdAt":      1,
			"trackingNumber": 1,
		}, &h.SortPagination{
			Limit: 99999,
		})
		if err != nil {
			return nil, sc, err
		}

		for i := range ros {
			// get the ordered products details from each invoice
			invoice, sc, err := oi.FindOne(m.BsonMap{
				"projectId": pid,
				"branchId":  bid,
				"orderId":   ros[i].ID,
			}, nil)
			if err != nil {
				return nil, sc, err
			}
			ips := invoice.Products
			for j := range ips {
				ips[j].CreatedAt = ros[i].CreatedAt
				ips[j].TrackingNumber = ros[i].TrackingNumber
				productsReturnedReprocessed[ips[j].GetKey()] = &ips[j]
			}
		}
	}

	return productsReturnedReprocessed, statusCode, err
}

func List(ctx iris.Context) {
	// get user
	user := ctx.Values().Get("user").(u.Payload)
	// set data filtering
	ord := o.Order{}
	err := ctx.ReadQuery(&ord)
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}
	// set pagination
	sp := h.SortPagination{}
	err = ctx.ReadQuery(&sp)
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}
	// set branch id filtering
	var branchIds []string
	bts, _ := json.Marshal(user.Branches)
	json.Unmarshal(bts, &branchIds)

	status := ord.Status
	if status != "" {
		// validate the status filter based on permission
		permissions := ctx.Values().Get("permissions").(map[string]prm.PermissionModule)
		if len(permissions) > 0 {
			statuses := []string{}
			arr := strings.Split(status, "|")
			for _, a := range arr {
				// if Transactions List status and read permission is allowed
				if perm, ok := permissions["transactions"]; ok && h.IsOne(perm.Read) && o.TransactionsStatus[a] {
					statuses = append(statuses, a)
				}

				// if Returns List status and read permission is allowed
				if perm, ok := permissions["returns"]; ok && h.IsOne(perm.Read) && o.ReturnsStatus[a] {
					statuses = append(statuses, a)
				}
			}
			ord.Status = strings.Join(statuses, "|")
		} else {
			c.ConflictError(ctx, h.GetError("PRM409"))
			return
		}
	}

	if ord.Status == "" {
		ord.Status = "null" // set to null string to return nothing
	}

	// set data payload filtering
	search := ctx.Request().URL.Query().Get("search")
	ord.BranchId = strings.Join(branchIds, "|")
	ord.ProjectId = user.ProjectId
	spa := o.SetSearchPayload(search, ord)

	paid := ctx.Request().URL.Query().Get("paid")
	switch paid {
	case "true":
		spa["paymentId"] = m.BsonMap{"$nin": o.UnpaidStatuses}
	case "false":
		spa["paymentId"] = o.UnpaidStatuses
	}
	// get order list
	data, meta, sc, err := o.FindMany(spa, nil, &sp)

	if sc != 200 || err != nil {
		c.InternalServerError(ctx, err)
		return
	}

	// set is paid
	for i := range data {
		isPaid := !slices.Contains(o.UnpaidStatuses, data[i].PaymentId)
		data[i].IsPaid = &isPaid
	}

	c.SuccessResponseWithMeta(ctx, data, meta)
}

func getReceiptProducts(invoiceProducts []oi.InvoiceProductDetails) (products []oi.InvoiceProductDetails) {
	for _, prod := range invoiceProducts {
		// append only needed data
		pd := oi.InvoiceProductDetails{
			Quantity:           prod.Quantity,
			ProductId:          prod.ProductId,
			VariantId:          prod.VariantId,
			ProductName:        prod.ProductName,
			VariantName:        prod.VariantName,
			Sku:                prod.Sku,
			TotalPrice:         prod.TotalPrice,
			Price:              prod.Price,
			Translation:        prod.Translation,
			VariantTranslation: prod.VariantTranslation,
			Children:           getReceiptProducts(prod.Children),
		}
		pd.ComputeProductTotalPrice()
		products = append(products, pd)
	}

	return products
}

func getReceipt(ctx iris.Context, orderId string) {
	token := ctx.GetHeader("Authorization")

	var wg sync.WaitGroup

	// get order details
	ord, err := o.FindById(ctx, orderId)
	if err != nil {
		c.BadRequestError(ctx, nil, h.ErrorsMap["ORD409"])
		return
	}

	projId := ord.ProjectId
	project := prj.Project{}
	method := opm.OfflinePaymentMethod{}
	invoice := oi.OrderInvoice{}
	cashier := u.Payload{}
	sc := iris.StatusOK

	wg.Add(4)
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		project, err = prj.FindByIdAndToken(token, projId)
		if err == nil {
			project.ClientAddress, _ = prj.GetAddress(projId, token)
		}
	}(&wg)
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		cashier, _, _ = u.FindOne(m.BsonMap{"_id": ord.CreatedBy}, m.BsonMap{"firstName": 1, "lastName": 1}, token)
	}(&wg)
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		method, _ = opm.FindById(ord.PaymentId)
	}(&wg)
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		// get the ordered products details from invoice
		invoice, sc, err = oi.FindOne(m.BsonMap{
			"projectId": projId,
			"branchId":  ord.BranchId,
			"orderId":   orderId,
		}, m.BsonMap{
			"products":             1,
			"createdAt":            1,
			"trackingNumber":       1,
			"parentTrackingNumber": 1,
			"invoiceType":          1,
			"branchDetails":        1,
			"qrCode":               1,
			"fileUrl":              1,
			"imageUrl":             1,
		})
	}(&wg)

	wg.Wait()

	if err != nil {
		c.ErrorResponse(ctx, sc, err)
		return
	}

	products := getReceiptProducts(invoice.Products)
	if o.RestaurantWorkflow[ord.Workflow] { // meaning restaurant transaction
		products = oi.Remap(invoice.Products)
	}

	methodName := strings.ToLower(method.Name)
	total := ord.TotalAmount
	change := h.GetMonetaryValue(ord.PaymentAmount - total)
	if change < 0 {
		change = 0
	}
	totalCash, totalCard, totalInstallment := 0.0, 0.0, 0.0
	switch methodName {
	case o.Cash:
		totalCash = ord.PaymentAmount
	case o.CardPayment:
		totalCard = ord.PaymentAmount
	case o.SplitPayment:
		metadata := ord.Metadata
		if metadata != nil {
			splitPayment := metadata.SplitPayment
			if len(splitPayment) > 0 && !o.NoPayment[ord.Status] {
				for _, s := range splitPayment {
					totalCash += s.Cash
					card := s.CardPayment
					if card != nil {
						totalCard += o.StringToFloat(card.TransactionAmount)
					}
				}
			}
		}
	case o.Installment:
		totalInstallment = ord.PaymentAmount
	}

	res := m.BsonMap{}
	res["_id"] = orderId
	res["paymentMethod"] = methodName
	res["items"] = products
	res["total"] = iris.Map{
		o.Cash:          totalCash,
		"card":          totalCard,
		o.Installment:   totalInstallment,
		"change":        change,
		"discount":      ord.DiscountAmount,
		"subtotal":      ord.SubTotal,
		"tax":           ord.TaxAmount,
		"total":         total,
		"loyaltyPoints": ord.LoyaltyPoints,
		"payments":      ord.Metadata,
	}
	res["companyName"] = project.CompanyName
	res["nameTranslation"] = project.NameTranslation
	res["addressTranslation"] = project.AddressTranslation
	res["registrationNumber"] = project.RegistrationNumber
	res["vatNumber"] = project.VatNumber
	res["invoiceIssueDate"] = invoice.CreatedAt
	res["invoiceNumber"] = invoice.TrackingNumber
	res["parentInvoiceNumber"] = invoice.ParentTrackingNumber
	res["invoiceType"] = invoice.InvoiceType
	res["address"] = project.GetAddressString()
	res["qrCode"] = invoice.QrCode
	res["receiptUrl"] = invoice.ImageUrl
	// res["logo"] = project.LogoUrl
	res["logo"] = hlp.GetProjectLogo(project)
	res["cashier"] = cashier.FirstName + " " + cashier.LastName

	c.SuccessResponse(ctx, res)
}

func GetReceipt(ctx iris.Context) {
	getReceipt(ctx, ctx.Params().Get("ID"))
}

func PrintReceipt(ctx iris.Context) {
	orderId := ctx.Params().Get("ID")

	// get order details
	ord, err := o.FindById(ctx, orderId)
	if err != nil {
		c.BadRequestError(ctx, nil, h.ErrorsMap["ORD409"])
		return
	}

	pid := ord.ProjectId
	// get the ordered products details from invoice
	invoice, sc, err := oi.FindOne(m.BsonMap{
		"projectId": pid,
		"branchId":  ord.BranchId,
		"orderId":   orderId,
	}, m.BsonMap{
		"_id":      1,
		"imageUrl": 1,
	})
	if err != nil {
		c.ErrorResponse(ctx, sc, err)
		return
	}

	imageUrl := invoice.ImageUrl
	if imageUrl == "" {
		c.ErrorResponse(ctx, iris.StatusConflict, errors.New("generating receipt in progress. Please try again"))
		return
	}

	b, _ := invoice.GetImageBytes()

	c.SuccessResponse(ctx, iris.Map{"image": base64.StdEncoding.EncodeToString(b), "url": imageUrl})
}

func getEmailReceiptProducts(invoiceProducts []oi.InvoiceProductDetails) (products []o.OrderProducts) {
	for _, p := range invoiceProducts {
		// assign product image url
		products = append(products, o.OrderProducts{
			Name:        p.ProductName,
			VariantName: p.VariantName,
			Sku:         p.Sku,
			Tax:         p.Tax,
			BasePrice:   p.UnitPrice,
			Price:       p.Price,
			Quantity:    int(p.Quantity),
			TotalPrice:  p.TotalPrice,
			ImageUrl:    p.ImageUrl,
			Children:    getEmailReceiptProducts(p.Children),
		})
	}

	return products
}

// @Summary Send Email
// @Description send receipt email
// @Accept		json
// @Produce		json
// @Success 200 {object}	response			    "success"
// @Failure 400 {object}  	common.ErrorResponse 	"bad request error"
// @Failure 422 {object}  	common.ErrorResponse 	"unprocessable entity error"
// @Failure 500 {object}  	common.ErrorResponse 	"error"
// @Router /checkout/email-receipt [post]
func EmailReceipt(ctx iris.Context) {
	data := o.EmailPayload{}
	err := ctx.ReadJSON(&data)
	if err != nil {
		c.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}
	// validate errors
	errs := h.Validate(data, "json")
	if len(errs) > 0 {
		c.BadRequestError(ctx, errs, h.ErrorsMap["RSG422"])
		return
	}

	var emailTemplate string
	switch data.EmailType {
	case "draft":
		c.BadRequestError(ctx, nil, h.ErrorsMap["ORDINV409"])
		return
	case "checkout":
		emailTemplate = "CUSTOMER_CHECKOUT_RECEIPT"
	case "order_complete", "order_complete_returned":
		emailTemplate = "RETAIL_COMPLETED_ORDER_RECEIPT"
	case "cancelled_seller":
		emailTemplate = "RETAIL_CANCELLED_ORDER_RECEIPT"
	case "returned":
		emailTemplate = "RETAIL_RETURNED_ORDER_RECEIPT"
	case "cancelled_seller_refund", "refunded":
		emailTemplate = "RETAIL_REFUNDED_ORDER_RECEIPT"
	case "refunded_replaced":
		emailTemplate = "RETAIL_REFUNDED_REPLACED_RECEIPT"
	}

	orderId := data.OrderId
	// get order details
	ord, err := o.FindById(ctx, orderId)
	if err != nil {
		c.BadRequestError(ctx, nil, h.ErrorsMap["ORD409"])
		return
	}

	pid := ord.ProjectId
	// get the ordered products details from invoice
	invoice, sc, err := oi.FindOne(m.BsonMap{
		"projectId": pid,
		"branchId":  ord.BranchId,
		"orderId":   orderId,
	}, m.BsonMap{
		"_id":            1,
		"products":       1,
		"billedTo":       1,
		"trackingNumber": 1,
		"fileUrl":        1,
	})
	if err != nil {
		c.ErrorResponse(ctx, sc, err)
		return
	}

	fileUrl := invoice.FileUrl
	if fileUrl == "" {
		c.ErrorResponse(ctx, iris.StatusConflict, errors.New("generating receipt in progress. Please try again"))
		return
	}

	parentId := ord.ParentId
	parentOrderNumber := ""
	if parentId != "" {
		// get order details
		parent, sc, err := o.FindOne(
			m.BsonMap{
				"_id": parentId,
			},
			m.BsonMap{
				"_id":            1,
				"trackingNumber": 1,
			},
		)
		if err != nil {
			c.ErrorResponse(ctx, sc, err)
			return
		}
		if parent.ID != nil {
			parentOrderNumber = parent.TrackingNumber
		}
	}

	pd := getEmailReceiptProducts(invoice.Products)

	// product replacement
	pr := []o.OrderProducts{}
	metadata := ord.Metadata
	if metadata != nil {
		pr = metadata.ProductReplacement
	}

	// get payment method details
	opmd, err := opm.FindById(ord.PaymentId)
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}
	// construct product details as html string
	odt, err := time.Parse("2006-01-02 15:04:05", ord.OrderDate)
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}

	ph := o.GetProductsHtml(pd)
	lp := ord.LoyaltyPoints
	if lp > 0 {
		ph += `<tr> <td style="padding:20px 5px 10px 5px" colspan="5"> Loyalty Points (used) </td> <td></td> <td style="padding:20px 5px 10px 5px;text-align:right">` + o.FormatWithSar(lp, true) + `</td> </tr>`
	}

	sa := o.FormatWithSar(h.GetMonetaryValue(ord.TotalAmount-ord.TaxAmount), true)

	params := map[string]string{
		"parentOrderNumber":  parentOrderNumber,
		"orderNumber":        ord.TrackingNumber,
		"orderDate":          odt.Format("01-02-2006"),
		"orderStatus":        ord.AdminStatus,
		"billedTo":           invoice.BilledTo,
		"paymentMethod":      opmd.Name,
		"paymentInstruction": ord.PaymentType,
		"productDetails":     ph,
		"productReplacement": o.GetProductsHtml(pr),
		"taxAmount":          o.FormatWithSar(ord.TaxAmount, true),
		"discountAmount":     o.FormatWithSar(ord.DiscountAmount, true),
		"shippingAmount":     o.FormatWithSar(ord.ShippingAmount, true),
		"totalAmount":        o.FormatWithSar(ord.TotalAmount, true),
		"subTotal":           sa,
		"reason":             ord.Reason,
		"file1":              fileUrl,
	}

	project, _ := prj.FindByIdAndToken(ctx.GetHeader("Authorization"), pid)

	go o.SendEmailOrderReceipt(project, params, emailTemplate, data.Email, []string{"file1::" + invoice.TrackingNumber + filepath.Ext(fileUrl)})

	c.SuccessResponse(ctx, nil)
}

// @Summary Send SMS
// @Description send receipt via SMS
// @Accept		json
// @Produce		json
// @Success 200 {object}	response			    "success"
// @Failure 400 {object}  	common.ErrorResponse 	"bad request error"
// @Failure 422 {object}  	common.ErrorResponse 	"unprocessable entity error"
// @Failure 500 {object}  	common.ErrorResponse 	"error"
// @Router /send-email [post]
func SmsReceipt(ctx iris.Context) {
	data := o.SmsPayload{}
	err := ctx.ReadJSON(&data)
	if err != nil {
		c.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}
	// validate errors
	errs := h.Validate(data, "json")
	if len(errs) > 0 {
		c.BadRequestError(ctx, errs, h.ErrorsMap["RSG422"])
		return
	}

	orderId := data.OrderId
	// get order details
	ord, err := o.FindById(ctx, orderId)
	if err != nil {
		c.BadRequestError(ctx, nil, h.ErrorsMap["ORD409"])
		return
	}

	ca := ord.CreatedAt.Format("Jan 02, 2006 15:04:05")
	pid := ord.ProjectId
	// get the ordered products details from invoice
	invoice, sc, err := oi.FindOne(m.BsonMap{
		"projectId": pid,
		"branchId":  ord.BranchId,
		"orderId":   orderId,
	}, m.BsonMap{
		"_id":            1,
		"billedTo":       1,
		"trackingNumber": 1,
		"imageUrl":       1,
		"branchDetails":  1,
	})
	if err != nil {
		c.ErrorResponse(ctx, sc, err)
		return
	}

	imageUrl := invoice.ImageUrl
	if imageUrl == "" {
		c.ErrorResponse(ctx, iris.StatusConflict, errors.New("generating receipt in progress. Please try again"))
		return
	}

	mobileNumber := strings.ReplaceAll(strings.ReplaceAll(data.MobileNumber, " ", ""), "+", "") // remove space and +
	message := url.QueryEscape("Hi " + invoice.BilledTo + ", \n\nThank you for your recent purchase at " + invoice.BranchDetails.Name + " at " + ca + ".\n\nInvoice: " + invoice.TrackingNumber + "\n\nClick the link below to download a copy of your receipt:\n\n" + imageUrl)
	url := "https://sms.connectsaudi.com/sendurl.aspx?user=Alhamrani&pwd=bp_bh6_u&senderId=Alhamrani&CountryCode=ALL&mobileno=" + mobileNumber + "&msgtext=" + message + "&smstype=3"

	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Timeout: time.Second * 40,
	}

	request, err := http.NewRequest(iris.MethodGet, url, nil)
	if err != nil {
		c.ErrorResponse(ctx, iris.StatusInternalServerError, err)
		return
	}

	response, err := client.Do(request)
	if err != nil {
		c.ErrorResponse(ctx, iris.StatusInternalServerError, err)
		return
	}
	defer response.Body.Close()

	bytes, err := io.ReadAll(response.Body)
	if err != nil {
		c.ErrorResponse(ctx, iris.StatusInternalServerError, err)
		return
	}

	apiResponse := string(bytes)
	if !strings.Contains(apiResponse, "Send Successful") {
		c.ErrorResponse(ctx, iris.StatusBadRequest, errors.New("failed to send SMS"))
		return
	}

	c.SuccessResponse(ctx, nil)
}

func validateReturnReprocess(ctx iris.Context, process int) (data oi.ReturnReprocessData, isValid bool) {
	ID := ctx.Params().Get("ID")
	user := ctx.Values().Get("user").(u.Payload)
	data.UserId = user.ID
	data.Token = ctx.GetHeader("Authorization")

	// get order first
	order, err := o.FindById(ctx, ID)
	if err != nil {
		c.InternalServerError(ctx, err)
		return data, isValid
	}
	data.Order = order

	productsReturnedReprocessed, sc, err := getProductsReturnedReprocessed(&order)
	if err != nil {
		c.ErrorResponse(ctx, sc, err)
		return
	}
	data.ReturnedReprocessedProducts = productsReturnedReprocessed

	opid := order.ProjectId
	obid := order.BranchId
	status := order.Status

	switch process {
	case oi.Reprocess:
		if status != "order_complete" {
			c.ErrorResponse(ctx, iris.StatusConflict, errors.New("invalid order status"))
			return
		}
	default:
		// check status if already fully returned
		if status == "order_complete_returned" {
			errData := h.ErrorsMap[conflictErrorCode[status]]
			returnedDate := order.UpdatedAt.Format("Monday, Jan 02, 2006")
			c.ErrorResponse(ctx, iris.StatusConflict, errors.New(errData.Description+" last "+returnedDate))
			return
		}
	}

	// get supervisor name first
	supervisors, sc, err := crtctr.GetSupervisors(ctx, opid, obid)
	if err != nil {
		c.ErrorResponse(ctx, sc, err)
		return data, isValid
	}

	// then check if password of supervisor is passed
	request := oi.ReturnReprocessPayload{}
	err = ctx.ReadJSON(&request)
	if err != nil {
		c.InternalServerError(ctx, err)
		return data, isValid
	}
	if process == oi.Reprocess && !h.StringArrayContains([]string{oi.Debit, oi.Credit}, request.NoticeType) {
		c.ErrorResponse(ctx, iris.StatusBadRequest, errors.New("invalid notice type"))
		return
	}
	data.Request = request

	// if password not passed, return indicator that requires password
	isValid = crtctr.ValidateSupervisor(ctx, supervisors, request.UserId, request.SupervisorCode)
	if !isValid {
		return data, isValid
	}

	// get the ordered products details from invoice
	invoice, sc, err := oi.FindOne(m.BsonMap{
		"projectId": opid,
		"branchId":  obid,
		"orderId":   ID,
	}, m.BsonMap{
		"_id":            1,
		"products":       1,
		"trackingNumber": 1,
	})
	if err != nil {
		c.ErrorResponse(ctx, sc, err)
		return
	}
	data.OrderedProducts = invoice.Products
	data.Order.ParentInvoiceTrackingNumber = invoice.TrackingNumber

	return data, true
}

func validateStatus(ctx iris.Context, status *string) (data o.OrderStatusData, isValid bool) {
	ID := ctx.Params().Get("ID")
	user := ctx.Values().Get("user").(u.Payload)
	data.UserId = user.ID
	data.Token = ctx.GetHeader("Authorization")
	data.ProjectId = user.ProjectId
	// get order first
	order, err := o.FindById(ctx, ID)
	if err != nil {
		c.InternalServerError(ctx, err)
		return data, false
	}
	data.Order = order

	if order.Status == "cancelled_seller" && *status == "refunded" {
		// change next status
		*status = "cancelled_seller_refund"
	} else if order.Status == "draft" && *status == "cancelled_seller" {
		// change next status
		*status = "cancelled_seller_draft"
	}

	// check status if already same
	if order.Status == *status {
		errData := h.ErrorsMap[conflictErrorCode[*status]]
		returnedDate := order.UpdatedAt.Format("Monday, Jan 02, 2006")
		c.ErrorResponse(ctx, iris.StatusConflict, errors.New(errData.Description+" last "+returnedDate))
		return data, false
	}

	// check if status change is valid
	wf, valid, msg := o.CheckIfAdminStatusTransitionValid(ctx, order.Status, *status)
	if !valid {
		var buffer bytes.Buffer
		buffer.WriteString("invalid status transition ")
		buffer.WriteString(order.Status)
		buffer.WriteString(" to ")
		buffer.WriteString(*status)
		if msg != "" {
			buffer.WriteString(", " + msg)
		}
		err = errors.New(buffer.String())
		c.ReturnError(ctx, iris.StatusBadRequest, err, nil)
		return
	}
	data.Workflow = wf

	// then check if password of supervisor is passed
	cp := o.OrderStatusPayload{}
	err = ctx.ReadJSON(&cp)
	if err != nil {
		c.InternalServerError(ctx, err)
		return data, false
	}

	// // skip password checking if status is cancelled_seller
	// if *status != "cancelled_seller" {
	// 	// get supervisor email first
	// 	opid := order.ProjectId
	// 	obid := order.BranchId

	// 	email := ""
	// 	supervisor, sc, err := getSupervisorDetails(ctx, opid, obid)
	// 	if err != nil {
	// 		c.ErrorResponse(ctx, sc, err)
	// 		return data, false
	// 	}
	// 	email = supervisor.Email
	// 	// if not passed, return indicator that requires password
	// 	password := cp.Password
	// 	if password == "" {
	// 		c.SuccessResponse(ctx, m.BsonMap{
	// 			"username":         email,
	// 			"passwordRequired": true,
	// 		})
	// 		return data, false
	// 	}
	// 	// validate password
	// 	// Compare the stored hashed password, with the hashed version of the password
	// 	if err := bcrypt.CompareHashAndPassword([]byte(supervisor.Password), []byte(password)); err != nil {
	// 		c.BadRequestError(ctx, nil, h.ErrorsMap["SPVPWD401"])
	// 		return data, false
	// 	}
	// }

	data.Request = cp

	return data, true
}

func InitiateReturn(ctx iris.Context) {
	// validate return
	data, isValid := validateReturnReprocess(ctx, oi.Return)
	if !isValid {
		return
	}

	returnedProducts := data.ReturnedReprocessedProducts
	products := data.OrderedProducts
	allowedProducts := []oi.InvoiceProductDetails{}
	for _, p := range products {
		// only return items that can be returned
		if returnedProducts[p.GetKey()] == nil {
			// check if returnable
			returnable, _ := oi.ValidateReturnable(p, data.Order)
			if returnable {
				// return only needed data
				allowedProducts = append(allowedProducts, oi.InvoiceProductDetails{
					Quantity:           p.Quantity,
					TotalPrice:         p.TotalPrice,
					ProductName:        p.ProductName,
					VariantName:        p.VariantName,
					ImageUrl:           p.ImageUrl,
					ProductId:          p.ProductId,
					VariantId:          p.VariantId,
					Translation:        p.Translation,
					VariantTranslation: p.VariantTranslation,
				})
			}
		}
	}

	// return
	c.SuccessResponse(ctx, allowedProducts)
}

func Return(ctx iris.Context) {
	user := ctx.Values().Get("user").(u.Payload)
	// validate return
	data, isValid := validateReturnReprocess(ctx, oi.Return)
	if !isValid {
		return
	}

	returnedProducts := data.ReturnedReprocessedProducts
	products := data.Request.Products
	if len(products) > 0 { // if password valid and there are selected products
		// validate if products are under the original order
		orderedProducts := data.OrderedProducts
		productMap := map[string]*oi.InvoiceProductDetails{}
		for i := range orderedProducts {
			// need to concat productId and variantId for mapping
			productMap[orderedProducts[i].GetKey()] = &orderedProducts[i]
		}
		for i, prod := range products {
			pid := prod.ProductId
			index := "Index " + fmt.Sprint(i)
			if pid != "" {
				key := prod.GetKey()
				originalProduct := productMap[key]
				if originalProduct == nil { // if does not exists
					c.ErrorResponse(ctx, iris.StatusBadRequest, errors.New(index+" is not included in the original order"))
					return
				}
				name := originalProduct.ProductName
				returnable, returnExpired := oi.ValidateReturnable(*originalProduct, data.Order)
				if !returnable { // check first if returnable
					c.ErrorResponse(ctx, iris.StatusBadRequest, errors.New(name+" is not allowed to be returned"))
					return
				} else if returnExpired { // returnable but expired
					c.ErrorResponse(ctx, iris.StatusBadRequest, errors.New(name+" is no more allowed to be returned"))
					return
				}
				returnData := returnedProducts[key]
				if returnData != nil {
					c.ErrorResponse(ctx, iris.StatusBadRequest, errors.New(name+" was already returned last "+returnData.CreatedAt.Format("Jan 02, 2006")))
					return
				}
				if prod.Quantity < 1 {
					c.ErrorResponse(ctx, iris.StatusBadRequest, errors.New(name+" must be at least one quantity"))
					return
				}
				if prod.Quantity > originalProduct.Quantity {
					c.ErrorResponse(ctx, iris.StatusBadRequest, errors.New(name+" is more than the purchased quantity"))
					return
				}
			} else {
				c.ErrorResponse(ctx, iris.StatusBadRequest, errors.New(index+" has no productId"))
				return
			}
		}

		// create new order with status returned
		data.Request.NoticeType = "credit" // assign as credit to have credit notice number
		order, sc, err := data.Process(user, oi.Return)
		if err != nil {
			c.ReturnError(ctx, sc, err, h.GetError(err.Error()))
			return
		}

		c.SuccessResponse(ctx, iris.Map{"_id": order.ID})

	} else {
		c.BadRequestError(ctx, nil, h.ErrorsMap["RETPRD400"])
	}
}

func GetRefundOptions(ctx iris.Context) {
	ID := ctx.Params().Get("ID")
	// get order first
	order, err := o.FindById(ctx, ID)
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}

	filter := opm.OfflinePaymentMethod{}
	// Get Request Query
	err = ctx.ReadQuery(&filter)
	if err != nil {
		c.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

	// set projectId from order
	filter.ProjectId = order.ProjectId
	filter.Status = "ACTIVE"

	sp := h.SortPagination{}
	err = ctx.ReadQuery(&sp)
	if err != nil {
		c.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

	bm := h.StructToMap(filter, "json", true)
	search := filter.Search
	if search != "" {
		delete(bm, "search")
		searchRegex := m.BsonMap{"$regex": search, "$options": "si"}
		bm["$or"] = []m.BsonMap{
			{"name": searchRegex},
		}
	}

	data := []opm.OfflinePaymentMethod{}
	paymentId := order.PaymentId
	if paymentId != "" {
		op, _ := opm.FindById(paymentId)
		name := op.Name
		lowerName := strings.ToLower(name)
		response, err := opm.Raw(bm, nil, &sp)
		sc := response.StatusCode
		if err != nil {
			c.ErrorResponse(ctx, sc, err)
			return
		}

		temp, err := opm.UnmarshalMany(response)
		if err != nil {
			c.ErrorResponse(ctx, sc, err)
			return
		}

	loop:
		for i := range temp {
			name := strings.ToLower(temp[i].Name)
			switch lowerName {
			case o.Cash:
				if name == lowerName {
					data = append(data, temp[i])
					break loop
				}
			case o.SplitPayment:
				switch name {
				// case o.CardPayment:
				// 	temp[i].Name = "Card"
				case lowerName:
					temp[i].Name = "Split Refund"
					data = append(data, temp[i])
					break loop
				}
				// data = append(data, temp[i])
			case o.CardPayment:
				if name != o.SplitPayment && name != o.Installment {
					if name == lowerName {
						temp[i].Name = "Card"
					}
					data = append(data, temp[i])
				}
			case o.Installment:
				if name == lowerName {
					metadata := order.Metadata
					if metadata != nil {
						installment := metadata.Installment
						if installment != nil {
							temp[i].InstallmentApp = installment.CardType
						}
					}
					data = append(data, temp[i])
					break loop
				}
			}
		}
	}

	c.SuccessResponse(ctx, data)
}

func Refund(ctx iris.Context) {
	status := "refunded"
	osd, isValid := validateStatus(ctx, &status)
	if !isValid {
		return
	}
	// get workflow
	wf := osd.Workflow
	if wf == nil {
		c.BadRequestError(ctx, nil, h.ErrorsMap["WRKFLW404"])
		return
	}
	order := osd.Order
	orderId := order.ID.(string)
	request := osd.Request

	adminNotes := request.AdminNotes
	splitRefund := request.SplitRefund
	products := request.Products
	// update metadata and status if needed
	metadata := order.Metadata
	if metadata == nil {
		metadata = &o.Metadata{}
	}
	installment := metadata.Installment
	prjId := order.ProjectId
	bid := order.BranchId
	oid := orderId
	if status == "refunded" { // if returned
		oid = order.ParentId // update parent order amounts instead
	}
	totalAmount := order.TotalAmount
	reason := osd.Request.Reason
	updateOrder := o.Order{
		ID:               orderId,
		Status:           status,
		AdminStatus:      wf.AdminTranslations[status],
		StorefrontStatus: wf.StorefrontTranslations[status],
		UpdatedBy:        osd.UserId,
		Reason:           reason,
		TrackingNumber:   order.GetNewTrackingNumber("REF-"), // update tracking number prefix
	}
	if len(splitRefund) > 0 { // meaning split refund
		refundAmount := 0.0
		splitPayment := metadata.SplitPayment

		// get card refunds first
		for _, s := range splitPayment {
			cardRefund := s.CardRefund
			if cardRefund != nil {
				// increase the refundable amount for the card transaction since this is already decreased on card refund API
				txnAmount := o.StringToFloat(cardRefund.TransactionAmount)
				totalAmount -= txnAmount // reduce also from toatalAmount for checking
			}
		}

		transaction := map[string]float64{}
		// _, cardTxnMap := ct.GetMap([]string{}, splitRefund)
		for _, s := range splitRefund {
			cash := s.Cash
			card := s.Card
			if cash != 0.0 {
				refundAmount += cash
				splitPayment = append(splitPayment, o.Payment{
					Cash: cash * -1, // save the refunded cash
				})
			} else if card != "" { // no need to process since already processed in card refund
				// cardTxn := cardTxnMap[card]
				// // validate type first
				// if cardTxn == nil || *cardTxn.TransactionType != ct.Refund {
				// 	errData := h.ErrorsMap["CRFTXN400"]
				// 	c.ErrorResponse(ctx, iris.StatusBadRequest, errors.New(errData.Description+" at index "+fmt.Sprint(i)))
				// 	return
				// }

				// terminalData := cardTxn.Details
				// terminalData.ID = card // save id for refund

				// // append the card refund data: update: no need since already appended on card refund API
				// // splitPayment = append(splitPayment, o.Payment{
				// // 	CardRefund: o.GetSimpleData(*terminalData),
				// // })

				// txnAmount := o.StringToFloat(terminalData.TransactionAmount)
				// // decrease the refundable amount for the card transaction: update: no need since already decreased on card refund API
				// // transaction[o.GetReferenceNumber(*terminalData)] += txnAmount

				// refundAmount += txnAmount
			}
		}

		refundAmount = h.GetMonetaryValue(refundAmount)
		totalAmount = h.GetMonetaryValue(totalAmount)
		if refundAmount < totalAmount {
			errData := h.ErrorsMap["SPRTTL400"]
			c.ErrorResponse(ctx, iris.StatusBadRequest, errors.New(errData.Description+". Need "+fmt.Sprint(h.GetMonetaryValue(totalAmount-refundAmount))+" more."))
			return
		}

		// update order
		metadata.SplitPayment = splitPayment
		updateOrder.Metadata = metadata

		go r.UpdateAmounts(oid, transaction, refundAmount) // reduce refundAmount from refundable cash
	} else if strings.HasPrefix(adminNotes, "|") { // meaning card refund
		terminalData := o.GetTerminalData(adminNotes)
		if terminalData.TransactionNumber == "" { // if invalid terminal data
			c.BadRequestError(ctx, nil, h.ErrorsMap["CRFTXN400"])
			return
		}

		// insert card refund transaction with status refunded
		ctxn := ct.CardTransaction{
			ProjectId:       prjId,
			BranchId:        bid,
			TransactionType: &ct.Refund,
			Status:          &ct.Refunded,
			ReferenceNumber: terminalData.TransactionNumber,
			Details:         terminalData,
		}
		ctxn.Insert()
		terminalData.ID = ctxn.ID.(string) // save id for reference

		// then save only the important data
		metadata.CardRefund = o.GetSimpleData(*terminalData)
		updateOrder.Metadata = metadata

		// update refundable amounts
		amount := o.StringToFloat(terminalData.TransactionAmount)
		cardPayment := metadata.CardPayment
		if cardPayment != nil {
			go r.UpdateAmounts(oid, map[string]float64{cardPayment.ID: amount}, amount)
		}
	} else if len(products) > 0 { // meaning product replacement
		pr := metadata.ProductReplacement
		pids := []string{}
		// get product details for each and validate
		for _, prod := range products {
			pid := prod.ProductId
			pids = append(pids, pid)
		}

		// attach all product data
		pMap, err := p.FindProductsWithCompleteData(bid, pids, nil)
		if err != nil {
			c.InternalServerError(ctx, err)
			return
		}

		// check stocks and total amount
		failedMessage := "Product Replacement Failed! "
		productsAmount := 0.0
		for _, prod := range products {
			prd := crt.GetCorespondingProduct(pMap, prod.ProductId, prod.VariantId, false)

			pname := prd.Name
			sku := prd.Sku
			status := prd.Status
			stocks := prd.Stocks
			quantity := prod.Quantity
			tax := prd.Tax
			bp := prd.BasePrice
			prc := prd.Price
			amount := prc * float64(quantity)

			vname := ""
			vid := prod.VariantId
			vt := map[string]string{}
			if vid != "" { // if there is variantId, update pname
				vname = p.GetVariantString(prd.Variants)
				pname += " (" + vname + ")"
				vt = p.GetVariantTranslation(prd.Variants)
			}

			// check if disabled
			if status == "INACTIVE" {
				c.ErrorResponse(ctx, iris.StatusConflict, errors.New(failedMessage+pname+" is not available"))
				return
			}

			if stocks != nil {
				errMsg := ""
				excessErrMsg := " and more than the returned amount. An excess of " + h.Format(h.GetMonetaryValue(amount-totalAmount), true) + "."
				if *stocks <= 0 { // no stocks
					errMsg += failedMessage + pname + " is out of stock"
					if amount > totalAmount {
						errMsg += excessErrMsg
					}
				} else if *stocks < quantity { // if total remaining is less than the quantity
					errMsg += failedMessage + pname + " does not have enough stocks (" + fmt.Sprint(*stocks) + " remaining)"
					if amount > totalAmount {
						errMsg += excessErrMsg
					}
				}
				if errMsg != "" {
					c.ErrorResponse(ctx, iris.StatusBadRequest, errors.New(errMsg))
					return
				}

			} else { // if no stocks is retrieved
				c.ErrorResponse(ctx, iris.StatusBadRequest, errors.New(failedMessage+pname+" is out of stock"))
				return
			}

			productsAmount += amount
			product := o.OrderProducts{
				Name:               pname,
				VariantName:        vname,
				Sku:                sku,
				Tax:                tax,
				BasePrice:          bp,
				Price:              prc,
				Quantity:           quantity,
				TotalPrice:         amount,
				Translation:        prd.Translation,
				VariantTranslation: vt,
			}
			images := prd.Images
			if len(images) > 0 {
				product.ImageUrl = images[0].ThumbUrl
			}
			pr = append(pr, product)
		}

		if productsAmount > totalAmount {
			c.ErrorResponse(ctx, iris.StatusBadRequest, errors.New(failedMessage+"Product amount is more than the returned amount. An excess of "+h.Format(h.GetMonetaryValue(productsAmount-totalAmount), true)+"."))
			return
		}

		// append the products replacement to metadata
		metadata.ProductReplacement = pr
		updateOrder.Metadata = metadata

		// update status to refunded_replaced
		status = "refunded_replaced"
		updateOrder.Status = status
		updateOrder.AdminStatus = wf.AdminTranslations[status]
		updateOrder.StorefrontStatus = wf.StorefrontTranslations[status]

		go r.UpdateAmounts(oid, nil, totalAmount) // reduce total from refundable cash even if the products amount is less than of it

		for _, prod := range products {
			// move stocks concurrently
			go func(item o.ProductDetail) {
				// move stocks concurrently
				bs.Move(bs.BranchStockMovement{
					BranchId:  bid,
					ProductId: item.ProductId,
					VariantId: item.VariantId,
					Movement:  &bs.OutBound,
					Quantity:  &item.Quantity,
					Reference: orderId,
				})
			}(prod)
		}
	} else if installment != nil {
		cardType := installment.CardType
		switch strings.ToLower(cardType) {
		case t.SmallCaseName:
			// refund installment first
			tamaraId := installment.TransactionNumber
			if reason == "" {
				reason = "Merchant refund"
			}
			tamaraData, sc, err := (&t.Data{
				TotalAmount: &t.Amount{
					Amount:   totalAmount,
					Currency: "SAR",
				},
				MerchantRefundId: updateOrder.TrackingNumber,
				Comment:          reason,
			}).Refund(tamaraId)
			if err != nil {
				c.ReturnError(ctx, sc, err, h.ErrorsMap["INSREF422"])
				return
			}
			ctid := installment.ID
			// get card transaction first to insert as refunded
			ctxn, sc, err := ct.FindOne(m.BsonMap{"_id": ctid}, m.BsonMap{
				"projectId":       1,
				"branchId":        1,
				"referenceNumber": 1,
				"details":         1,
			})
			if err != nil {
				c.ReturnError(ctx, sc, err, h.ErrorsMap["INSAPP422"])
				return
			}

			// update details
			terminalData := *ctxn.Details
			terminalData.Date = time.Now().Format(o.CardPaymentDateLayout)
			refundId := tamaraData.RefundId
			terminalData.TransactionNumber = refundId // save the refundId
			terminalData.TransactionAmount = o.GetTransactionAmount(totalAmount)

			// insert card refund transaction with status refunded
			ctxn.TransactionType = &ct.Refund
			ctxn.ReferenceNumber = refundId
			ctxn.Status = &ct.Refunded
			ctxn.Details = &terminalData
			ctxn.ID = nil // remove ID to insert as new
			ctxn.Insert()
			terminalData.ID = ctxn.ID.(string) // save id for reference

			// then save only the important data
			metadata.InstallmentRefund = o.GetSimpleData(terminalData)
			updateOrder.Metadata = metadata

			// update refundable amounts
			go r.UpdateAmounts(oid, map[string]float64{ctid: totalAmount}, totalAmount)
		default:
			// return error
			c.BadRequestError(ctx, nil, h.ErrorsMap["INSAPP400"])
			return

		}
	}

	go updateOrder.Update() // update order including metadata and tracking number

	c.SuccessResponse(ctx, iris.Map{"_id": orderId})
}

func Cancel(ctx iris.Context) {
	status := "cancelled_seller"
	osd, isValid := validateStatus(ctx, &status)
	if !isValid {
		return
	}
	// get workflow
	wf := osd.Workflow
	if wf == nil {
		c.BadRequestError(ctx, nil, h.ErrorsMap["WRKFLW404"])
		return
	}
	order := osd.Order
	orderId := order.ID.(string)
	// update order status
	request := osd.Request
	(o.Order{
		ID:               orderId,
		Status:           status,
		AdminStatus:      wf.AdminTranslations[status],
		StorefrontStatus: wf.StorefrontTranslations[status],
		UpdatedBy:        osd.UserId,
		Reason:           request.Reason,
		TrackingNumber:   order.GetNewTrackingNumber("CAN-"), // update tracking number prefix
	}).Update()

	if status == "cancelled_seller_draft" { // if cancelling draft order only
		c.SuccessResponse(ctx, o.Order{ID: orderId})
		return
	}

	oid, sc, err := oi.FindOne(m.BsonMap{"orderId": orderId}, nil)
	if err != nil {
		c.ReturnError(ctx, sc, err, h.GetError(err.Error()))
		return
	}

	// move stocks concurrently
	for _, i := range oid.Products {
		go func(item oi.InvoiceProductDetails) {
			quantity := int(i.Quantity)
			bs.Move(bs.BranchStockMovement{
				BranchId:  order.BranchId,
				ProductId: item.ProductId,
				VariantId: item.VariantId,
				Movement:  &bs.Return,
				Quantity:  &quantity,
				Reference: orderId,
			})
		}(i)
	}

	res := o.Order{ID: orderId}
	// if immediate cancel/refund, return necessary data for refund
	if h.IsTrue(request.ImmediateCancel) {
		// return only needed fields
		temp := getResponseData(order, status, nil, nil)
		res.SubTotal = temp.SubTotal
		res.TaxAmount = temp.TaxAmount
		res.DiscountAmount = temp.DiscountAmount
		res.ShippingAmount = temp.ShippingAmount
		res.RefundedAmount = temp.RefundedAmount
		res.TotalAmount = temp.TotalAmount
		res.PaymentId = temp.PaymentId
		res.TransactionNumber = temp.TransactionNumber
		res.CardNumber = temp.CardNumber
		res.CardType = temp.CardType
		res.SplitPayment = temp.SplitPayment
	}

	c.SuccessResponse(ctx, res)
}

func getReprocessableProducts(products []oi.InvoiceProductDetails, reprocessedProducts map[string]*oi.InvoiceProductDetails) []oi.InvoiceProductDetails {
	allowedProducts := []oi.InvoiceProductDetails{}
	for _, p := range products {
		// only return items that can be reprocessed
		if reprocessedProducts[p.GetKey()] == nil {
			p.ComputeProductTotalPrice()
			allowedProducts = append(allowedProducts, p)
		}
	}

	return allowedProducts
}

func InitiateReprocess(ctx iris.Context) {
	// validate return
	data, isValid := validateReturnReprocess(ctx, oi.Reprocess)
	if !isValid {
		return
	}

	c.SuccessResponse(ctx, getOrderedProducts(getReprocessableProducts(data.OrderedProducts, data.ReturnedReprocessedProducts), nil, nil, nil))
}

func resetValues(data *oi.InvoiceProductDetails, quantity float64) {
	data.Quantity = quantity
	data.Price = 0
	data.UnitPrice = 0
	data.Tax = 0
	data.Discount = 0
	// set total price based on remaining quantity
	data.TotalPrice = 0
}

func getNewProducts(products map[string]oi.InvoiceProductDetails, orderedProducts []oi.InvoiceProductDetails, noticeType string) ([]oi.InvoiceProductDetails, error) {
	newProducts := []oi.InvoiceProductDetails{}
	// check for price or quantity change
	for i, prod := range products {
		idx, err := strconv.Atoi(i)
		if err != nil {
			return newProducts, errors.New("invalid product index: " + i)
		}
		isPriceUpdated := false
		if idx < 0 || idx > len(orderedProducts)-1 { // if index does not exists
			return newProducts, errors.New("index " + fmt.Sprint(i) + " is not included in the original order")
		}
		originalProduct := orderedProducts[idx]
		op := originalProduct.Price
		diffPrice := h.GetMonetaryValue(prod.Price - op)
		switch noticeType {
		case "debit": // debit notice
			if diffPrice > 0 {
				isPriceUpdated = true
				// set the new price to the difference of new to old
				originalProduct.Price = diffPrice
				originalProduct.UnitPrice = diffPrice
				// then set total price based on quantity
				originalProduct.TotalPrice = h.GetMonetaryValue(diffPrice * originalProduct.Quantity)
				// then zero tax and discount amount
				originalProduct.Tax = 0
				originalProduct.Discount = 0
			} else {
				// set all to zero to not be calculated
				originalProduct.Price = 0
				originalProduct.UnitPrice = 0
				originalProduct.TotalPrice = 0
				originalProduct.Tax = 0
				originalProduct.Discount = 0
			}

			// check if there is price change in children
			children := prod.ChildrenMap
			for j, child := range children {
				idx2, err := strconv.Atoi(j)
				if err != nil {
					return newProducts, errors.New("invalid child index of " + originalProduct.ProductName + ":" + i)
				}
				if idx2 < 0 || idx2 > len(originalProduct.Children)-1 { // if index does not exists
					return newProducts, errors.New("child index " + j + " of " + originalProduct.ProductName + " is not included in the original order")
				}
				originalChild := originalProduct.Children[idx2]
				op := originalChild.Price
				np := child.Price
				diffPrice := h.GetMonetaryValue(np - op)
				if diffPrice > 0 {
					isPriceUpdated = true
					// set the new price to the difference of new to old
					originalChild.Price = diffPrice
					originalChild.IsPriceUpdated = true
					// then set total price based on quantity
					originalChild.TotalPrice = h.GetMonetaryValue(diffPrice * originalChild.Quantity)
					// then zero tax and discount amount
					originalChild.Tax = 0
					originalChild.Discount = 0
					originalProduct.Children[idx2] = originalChild
				}
			}

			if isPriceUpdated {
				// if there is price update whether on main or child,
				// set the children prices and total prices to zero if not updated
				children := originalProduct.Children
				for j := range children {
					if !children[j].IsPriceUpdated {
						children[j].Price = 0
						children[j].TotalPrice = 0
					}
				}
				newProducts = append(newProducts, originalProduct)
			}
		case "credit": // credit notice
			if diffPrice < 0 {
				diffPrice *= -1 // update the price to be multiplied for total price later
				isPriceUpdated = true
				// set the new price to the difference of new to old
				originalProduct.Price = diffPrice
				originalProduct.UnitPrice = diffPrice
				// then set total price based on quantity
				originalProduct.TotalPrice = h.GetMonetaryValue(diffPrice * originalProduct.Quantity)
				// then zero tax and discount amount
				originalProduct.Tax = 0
				originalProduct.Discount = 0
			} else {
				// set all to zero to not be calculated
				originalProduct.Price = 0
				originalProduct.UnitPrice = 0
				originalProduct.TotalPrice = 0
				originalProduct.Tax = 0
				originalProduct.Discount = 0
			}

			temp := oi.InvoiceProductDetails{}
			isQuantityUpdated := false // for checking if to update children price also
			oq := originalProduct.Quantity
			diffQuantity := prod.Quantity - oq
			quantity := oq
			remainingQuantity := quantity
			if diffQuantity < 0 {
				isQuantityUpdated = true
				quantity = diffQuantity * -1

				// set quantity
				originalProduct.Quantity = quantity
				originalProduct.IsQuantityUpdated = true

				// need to set price to original price if quantity is changed
				originalProduct.Price = op
				originalProduct.UnitPrice = op

				// then set total price based on new quantity if changed
				originalProduct.TotalPrice = h.GetMonetaryValue(op * quantity)

				remainingQuantity = oq - quantity
				if isPriceUpdated { // meaning price and quantity is changed
					// need to clone the original product if quantity is changed
					oi.Copy(originalProduct, &temp)
					// need to set price to updated price
					temp.Price = diffPrice
					temp.UnitPrice = diffPrice
					temp.Quantity = remainingQuantity
					// set total price based on remaining quantity
					temp.TotalPrice = h.GetMonetaryValue(diffPrice * remainingQuantity)
				}
			}

			// check if there is price and quantity change in children
			children := prod.ChildrenMap
			originalChildren := originalProduct.Children
			isAnyChildPriceUpdated := false
			// need to parse all children to update quantity if main product quantity is changed
			for j, originalChild := range originalChildren {
				op := originalChild.Price
				np := op
				isChildPriceUpdated := false
				diffPrice := 0.0
				// check if child will be included on reprocessing
				if child, ok := children[fmt.Sprint(j)]; ok {
					np = child.Price
					diffPrice = h.GetMonetaryValue(np - op)
					if diffPrice < 0 {
						diffPrice *= -1 // update the price to be multiplied for total price later
						isAnyChildPriceUpdated = true
						isChildPriceUpdated = true
						// set the new price to the difference of new to old
						originalChild.UnitPrice = diffPrice
						originalChild.Price = diffPrice
						originalChild.IsPriceUpdated = isChildPriceUpdated
						// then set total price based on quantity
						originalChild.TotalPrice = h.GetMonetaryValue(diffPrice * originalChild.Quantity)
						// then zero tax and discount amount
						originalChild.Tax = 0
						originalChild.Discount = 0
						// reassign to main product children
						originalProduct.Children[j] = originalChild
					}
				}

				if isQuantityUpdated { // true if main product quantity is changed
					// reset child data to original price
					originalChild.IsQuantityUpdated = true
					originalChild.Quantity = quantity
					originalChild.UnitPrice = op
					originalChild.Price = op

					// then set total price based on new quantity
					originalChild.TotalPrice = h.GetMonetaryValue(op * quantity)
					// then zero tax and discount amount
					originalChild.Tax = 0
					originalChild.Discount = 0

					// reassign to main product children
					originalChildren[j] = originalChild

					// need to clone the original child to be appended on the cloned product
					tempChild := oi.InvoiceProductDetails{}
					oi.Copy(originalChild, &tempChild)

					// if price and quantity of the main product are updated
					// meaning main product is already cloned
					if isPriceUpdated {
						// set first the temp child with zero values
						resetValues(&tempChild, remainingQuantity)
					}
					if isChildPriceUpdated { // meaning child price and quantity is changed
						// if no clone of main product yet since the price of main product is not changed; only quantity
						if temp.ProductId == "" {
							oi.Copy(originalProduct, &temp)
							temp.Quantity = remainingQuantity
							temp.UnitPrice = 0
							temp.Price = 0
							temp.TotalPrice = 0
							temp.Tax = 0
							temp.Discount = 0
						}

						tempChild.Quantity = remainingQuantity
						// need to set price to updated price
						tempChild.Price = diffPrice
						tempChild.UnitPrice = diffPrice
						// set total price based on remaining quantity
						tempChild.TotalPrice = h.GetMonetaryValue(diffPrice * remainingQuantity)
					} else {
						tempChild.Quantity = remainingQuantity
					}
					// reassign to cloned product children
					temp.Children[j] = tempChild
				}
			}

			if isPriceUpdated || isQuantityUpdated || isAnyChildPriceUpdated {
				// if there is price or quantity update whether on main or child,
				// set the children prices and total prices to zero if not updated
				children := originalProduct.Children
				for j := range children {
					if !children[j].IsPriceUpdated && !children[j].IsQuantityUpdated {
						originalProduct.Children[j].Price = 0
						originalProduct.Children[j].TotalPrice = 0
					}
				}
				newProducts = append(newProducts, originalProduct)
			}
			if temp.ProductId != "" { // meaning a clone has been created
				newProducts = append(newProducts, temp)
			}

		}
	}

	return newProducts, nil
}

func ReprocessCompute(ctx iris.Context) {
	// user := ctx.Values().Get("user").(u.Payload)
	// validate return
	data, isValid := validateReturnReprocess(ctx, oi.Reprocess)
	if !isValid {
		return
	}

	// validate required fields
	// var temp any
	request := data.Request
	products := request.ProductMap
	total := 0.0
	if len(products) > 0 { // if password valid and there are selected products
		newProducts, err := getNewProducts(products, getReprocessableProducts(data.OrderedProducts, data.ReturnedReprocessedProducts), data.Request.NoticeType)
		if err != nil {
			c.ErrorResponse(ctx, iris.StatusBadRequest, err)
			return
		}

		// temp = newProducts
		for _, p := range newProducts {
			p.ComputeProductTotalPrice()
			total += p.SumPrice
		}
	}

	total = h.GetMonetaryValue(total)
	payment := request.PaymentAmount
	change := h.GetMonetaryValue(payment - total)
	if change < 0 {
		change = 0.0
	}

	// c.SuccessResponse(ctx, iris.Map{
	// 	"products": temp,
	// 	"computation": crt.Cart{
	// 		Summary: &crt.Summary{
	// 			TotalAmount:  total,
	// 			TaxableSales: total,
	// 			Change:       change,
	// 		},
	// 	},
	// })

	c.SuccessResponse(ctx, crt.Cart{
		Summary: &crt.Summary{
			TotalAmount:  total,
			TaxableSales: total,
			Change:       change,
		},
	})
}

func Reprocess(ctx iris.Context) {
	user := ctx.Values().Get("user").(u.Payload)
	// validate return
	data, isValid := validateReturnReprocess(ctx, oi.Reprocess)
	if !isValid {
		return
	}

	// validate required fields
	request := data.Request
	errs := h.Validate(request, "json")
	if len(errs) > 0 {
		c.BadRequestError(ctx, errs, nil)
		return
	}

	// process payment here for card, split payment and installment

	products := request.ProductMap
	if len(products) > 0 { // if password valid and there are selected products
		newProducts, err := getNewProducts(products, getReprocessableProducts(data.OrderedProducts, data.ReturnedReprocessedProducts), data.Request.NoticeType)
		if err != nil {
			c.ErrorResponse(ctx, iris.StatusBadRequest, err)
			return
		}

		if len(newProducts) > 0 {
			// update order data
			request := data.Request
			data.Order.PaymentType = request.PaymentType
			data.Order.PaymentId = request.PaymentId
			data.Order.PaymentAmount = request.PaymentAmount
			data.Order.AdminNotes = "" // empty
			// create new order with status order_complete
			data.Request.Products = newProducts
			order, sc, err := data.Process(user, oi.Reprocess)
			if err != nil {
				c.ReturnError(ctx, sc, err, h.GetError(err.Error()))
				return
			}

			getReceipt(ctx, order.ID.(string))
		} else {
			c.ErrorResponse(ctx, iris.StatusBadRequest, errors.New("no increased price in the original order"))
			return
		}
	} else {
		c.BadRequestError(ctx, nil, h.ErrorsMap["RETPRD400"])
	}
}

func Pay(ctx iris.Context) {
	order, _, products, _, invoice, success := show(ctx)
	if !success {
		return
	}

	if invoice.ID == nil {
		c.ConflictError(ctx, h.GetError("ORDINV409"))
		return
	}

	// if paymentId is already set, meaning already paid
	if order.PaymentId != o.NewOrder {
		c.ConflictError(ctx, h.GetError("ORDPAY409"))
		return
	}

	_ = invoice
	ID := ctx.Params().Get("ID")
	user := ctx.Values().Get("user").(u.Payload)
	uid := user.ID
	upid := user.ProjectId
	bid := order.BranchId
	token := ctx.GetHeader("Authorization")
	process := order.Workflow

	// get workflow first for adding payment received status logs
	workflow := prj.GetProjectWorkflow(upid, token, process)
	if workflow == nil {
		c.InternalServerError(ctx, nil, h.ErrorsMap["WRKFLW500"])
		return
	}

	// process payments

	data := o.CheckoutOrder{}
	h.Copy(order, &data) // remap to order holder
	err := ctx.ReadJSON(&data)
	if err != nil {
		c.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

	// reset payment and fulfillment type for tracking purposes
	data.PaymentType = order.PaymentType
	data.FulfillmentType = order.FulfillmentType

	// remap values to cart struct so can reuse checkout functions
	cartItems := []mci.MenuCartItem{}
	for i, item := range invoice.Products {
		quantity := int(item.Quantity)
		cartItems = append(cartItems, mci.MenuCartItem{
			Quantity: &quantity,
			MenuId:   item.MenuId,
			Menu: &mn.Menu{
				BasePrice: item.UnitPrice,
				Tax:       item.Tax,
			},
		})
		invoice.Products[i].Children = nil // need to remove to not include in updating invoice products
	}
	cart := crt.Cart{
		BranchId:  data.BranchId,
		MenuItems: cartItems,
		Summary: &crt.Summary{
			TaxableSales: data.SubTotal,
			TaxAmount:    data.TaxAmount,
			Discount:     data.DiscountAmount,
			TotalAmount:  data.TotalAmount,
		},
	}

	ctx.Values().Set("paymentId", data.PaymentId)
	cart, err = mcctr.ApplyDiscountToCart(ctx, &cart)
	if err != nil {
		cart.DiscountResult = &crt.DiscountResult{
			DiscountMessage: err.Error(),
		}
	}

	// set discountId
	ds := cart.DiscountResult
	if ds != nil {
		data.DiscountId = ds.DiscountId
	}

	// reassign amounts
	data.SubTotal = cart.Summary.TaxableSales
	data.TaxAmount = cart.Summary.TaxAmount
	data.DiscountAmount = cart.Summary.Discount
	data.TotalAmount = cart.Summary.TotalAmount

	custId := data.UserId
	// decrease total amount based on user's loyalty points
	loyaltyPointsUsed, err := cart.ValidateLoyaltyPoints(custId, upid, data.LoyaltyPoints)
	if loyaltyPointsUsed && err != nil {
		c.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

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
			c.ErrorResponse(ctx, sc, err)
			return
		}

		cId := customer.ID
		if cId == "" {
			c.InternalServerError(ctx, nil, h.ErrorsMap["CKO400"])
			return
		}

		billedTo = customer
		data.UserId = cId
	} else {
		customer, err := cust.GetById(custId)
		if err != nil {
			c.ErrorResponse(ctx, iris.StatusInternalServerError, err)
			return
		}
		billedTo = customer
	}

	// validate errors
	errs := h.Validate(data, "json")
	if len(errs) > 0 {
		c.BadRequestError(ctx, errs, h.ErrorsMap["RSG422"])
		return
	}

	methodName, tamaraOrderId, totalCash, totalCard, totalInstallment, cardTxnIds, transaction, success := mnctr.ProcessPayment(ctx, &data, upid, bid)
	if !success {
		return
	}

	data.UpdatedBy = uid
	request := data.UpdateRequest()
	response, err := c.ProcessRequest(ctx, request)
	if err != nil {
		return
	}

	// get order ID as reference of outbound
	cod, err := o.UnmarshalResponse(response)
	if err != nil {
		c.InternalServerError(ctx, err, h.ErrorsMap["CKO400"])
		return
	}
	cod.MethodName = hlp.ToTitle(methodName) // for generation of invoice for payment method
	totalAmount := cod.TotalAmount
	oid := fmt.Sprint(cod.ID)
	ouid := cod.UserId

	res := iris.Map{"_id": oid}

	var wg sync.WaitGroup
	wg.Add(1)
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		// get project data for generating receipt
		project, _ := prj.FindByIdAndToken(token, upid)
		cashier, _, _ := u.FindOne(m.BsonMap{"_id": uid}, m.BsonMap{"firstName": 1, "lastName": 1}, token)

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

		// update invoice data first
		firstName := billedTo.FirstName
		lastName := billedTo.LastName
		fullName := firstName + " " + lastName
		customerEmail := billedTo.Email
		if fullName == "Walk In Customer" || customerEmail == "" { // if walk in customer, set same with billed to
			customerEmail = fullName
		}
		ipd := oi.ProcessInvoiceData{
			FirstName:     firstName,
			LastName:      lastName,
			BilledTo:      fullName,
			CustomerEmail: customerEmail,
			BranchDetails: *invoice.BranchDetails,
		}
		invid := invoice.ID
		ipd.InvoiceId = invid
		ipd.GetProcessInvoice(invoice.Products, billedTo, cod, project, 0, 0)
		invoice, err = oi.FindById(invid.(string)) // need to get the updated invoice data
		if err == nil {
			// then process receipt
			invoiceNumber := invoice.TrackingNumber
			issueDate := *invoice.CreatedAt
			address, qrCode := mnctr.ProcessReceipt(invoice, cod, user, project, total, ta, token, methodName)

			res["invoiceIssueDate"] = issueDate
			res["invoiceNumber"] = invoiceNumber
			res["address"] = address
			res["qrCode"] = qrCode
			res["logo"] = hlp.GetProjectLogo(project)
			res["cashier"] = cashier.FirstName + " " + cashier.LastName
		}
	}(&wg)

	// record refundable amounts
	wg.Add(1)
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		(&r.Refundable{
			OrderId:     ID,
			Transaction: transaction,
		}).Insert()
	}(&wg)

	// increase total orders and sales of customer
	wg.Add(1)
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		(&cust.SalesData{
			CustomerId: custId,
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

	wg.Add(1)
	go func(wg *sync.WaitGroup) {
		defer wg.Done()

		// raw query the inserting of order status logs to not conflict with the status movements from the kanban board
		adminStatuses := workflow.AdminTranslations
		storefrontStatuses := workflow.StorefrontTranslations
		newStatus := o.PaymentReceived

		now := time.Now()
		// generate unique document ID (META().id)
		docId := strings.ReplaceAll(uuid.New().String(), "-", "")
		crt.RawQuery(m.QueryData{
			Raw: "INSERT INTO order_status_logs AS a VALUES ($key, $value) RETURNING a.*;",
			Values: m.BsonMap{
				"$key": docId,
				"$value": m.BsonMap{
					"_id":              docId,
					"orderId":          ID,
					"adminStatus":      adminStatuses[newStatus],
					"storefrontStatus": storefrontStatuses[newStatus],
					"status":           newStatus,
					"updatedBy":        user.ID,
					"createdAt":        now,
					"updatedAt":        now,
				},
			},
		})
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

	wg.Wait()

	c.SuccessResponse(ctx, res)
}
