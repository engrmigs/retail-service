package cart

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"

	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
	ci "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/cart_item"
	lm "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/loyalty_membership"
	md "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/media"
	mn "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/menu"
	mci "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/menu_cart_item"
	p "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/product"
	rp "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/related_product"
	u "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/user"
)

const (
	module    = "carts"
	Separator = "::"
)

var zero = 0

type Summary struct {
	TaxableSales float64 `json:"taxableSales"`
	TaxAmount    float64 `json:"taxAmount"`
	Discount     float64 `json:"discountAmount"`
	TotalAmount  float64 `json:"totalAmount"`
	Change       float64 `json:"change,omitempty"`
}

type FreeItemView struct {
	ProductId string `json:"productId,omitempty"`
	VariantId string `json:"variantId,omitempty"`
	Quantity  *int   `json:"quantity,omitempty"`

	Product *p.Product `json:"product,omitempty"`
}
type DiscountResult struct {
	TotalDiscount   string         `json:"totalDiscount,omitempty"`
	DiscountCode    string         `json:"discountCode,omitempty"`
	DiscountId      string         `json:"discountId,omitempty"`
	DiscountMessage string         `json:"discountMessage,omitempty"`
	FreeItems       []FreeItemView `json:"freeItems,omitempty"`
}
type Cart struct {
	ID         interface{} `json:"_id,omitempty"`
	ProjectId  string      `json:"projectId,omitempty" validate:"required"`
	BranchId   string      `json:"branchId,omitempty" validate:"required"`
	UserId     string      `json:"userId,omitempty" validate:"required"`
	TotalPrice *float64    `json:"totalPrice,omitempty"`
	Status     string      `json:"status,omitempty" validate:"required"`
	CreatedAt  *time.Time  `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt  *time.Time  `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`

	// linked data
	Items     []ci.CartItem      `json:"items,omitempty"`
	MenuItems []mci.MenuCartItem `json:"menuItems,omitempty"`

	// summary
	Summary        *Summary        `json:"summary,omitempty"`
	DiscountResult *DiscountResult `json:"discountResult,omitempty"`
}

func (data *Cart) Unmarshal(response s.Response) error {
	bytes, err := json.Marshal(response.Data)
	if err != nil {
		return err
	}
	err = json.Unmarshal(bytes, data)
	if err != nil {
		return err
	}
	return nil
}

func UnmarshalArray(data *[]Cart, response s.Response) error {
	bytes, err := json.Marshal(response.Data)
	if err != nil {
		return err
	}
	err = json.Unmarshal(bytes, data)
	if err != nil {
		return err
	}
	return nil
}

func UnmarshalResponse(response s.Response) (data Cart, err error) {
	bytes, err := json.Marshal(response.Data)
	if err != nil {
		return data, err
	}
	err = json.Unmarshal(bytes, &data)
	if err != nil {
		return data, err
	}
	return data, nil
}

func UnmarshalMany(resp s.Response) (data []Cart, err error) {
	bytes, err := json.Marshal(resp.Data)
	if err != nil {
		return data, err
	}
	err = json.Unmarshal(bytes, &data)
	if err != nil {
		return data, err
	}
	return data, nil
}

func (data *Cart) Insert() (statusCode int, err error) {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module,
		Method: "POST",
		Body:   data,
	}
	res, err := request.Consume()
	statusCode = res.StatusCode
	if err != nil {
		return statusCode, err
	}

	data.Unmarshal(res)

	return statusCode, err
}

func Raw(filter, projection m.BsonMap, pagination *h.SortPagination) (s.Response, error) {
	proj := m.BsonMap{
		"_id":        1,
		"totalPrice": 1,
	}
	if len(projection) > 0 {
		proj = projection
	}
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/raw",
		Method: "POST",
		Body: m.RawData{
			Data:       filter,
			Projection: &proj,
			Meta:       pagination,
		},
	}

	return request.Consume()
}

func FindOne(filter, projection m.BsonMap) (data Cart, statusCode int, err error) {
	response, err := Raw(filter, projection, nil)
	if err != nil {
		return data, statusCode, err
	}

	statusCode = response.StatusCode
	if statusCode == 200 {
		data, err = UnmarshalResponse(response)
	}

	return data, statusCode, err
}

func FindMany(filter, projection m.BsonMap, pagination *h.SortPagination) (data []Cart, statusCode int, err error) {
	response, err := Raw(filter, projection, pagination)
	if err != nil {
		return data, statusCode, err
	}

	statusCode = response.StatusCode
	if statusCode == 200 {
		data, err = UnmarshalMany(response)
	}

	meta := response.Meta
	if meta != nil {
		*pagination = *meta
	}

	return data, statusCode, err
}

func GetCorespondingProduct(productMap map[string]p.Product, productId, variantId string, isCheckout bool) p.Product {
	prd := productMap[productId]
	if prd.ID != nil {
		variantsMap := prd.VariantsMap
		vid := variantId
		prd.HasVariants = nil // empty to not return anymore
		if vid != "" {
			v := variantsMap[vid]
			if v != nil {
				// if found, update main product data based on variants data
				prd.Sku = v.Sku
				prd.MaxOrder = v.MaxOrder
				prd.Stocks = v.Stocks
				prd.BasePrice = v.BasePrice
				prd.Price = v.Price
				prd.Tax = v.Tax
				prd.DiscountPrice = v.DiscountPrice
				prd.DiscountComputation = v.DiscountComputation
				prd.Status = v.Status
				image := v.Image
				if image != nil {
					prd.Images = []md.Media{*image}
				}
				if isCheckout {
					// do not return if not checkout
					prd.MinOrder = v.MinOrder
					prd.TrackQuantity = v.TrackQuantity
					prd.LowStockLimit = v.LowStockLimit
				}
				// return only the variants details since variant data is already remapped on main product data
				prd.Variants = []p.ProductVariant{{
					Details:            v.Details,
					DetailsTranslation: v.DetailsTranslation,
				}}
				prd.VariantsMap = nil // empty map to not return any more
			} else {
				h.LogAny(vid + " not found")
			}
		}
		// empty to not return
		prd.HasRelatedProducts = nil
		prd.RelatedProducts = nil
	}

	return prd
}

func (data *Cart) RemapItems() {
	items := data.Items
	cartItemMap := map[string][]ci.CartItem{}
	for i, item := range items {
		pid := item.ParentId
		if pid != "" {
			cartItemMap[pid] = append(cartItemMap[pid], items[i])
		}
	}

	arr := []ci.CartItem{}
	for _, item := range items {
		cis := cartItemMap[item.ID.(string)]
		if len(cis) > 0 {
			item.Children = cis
		}
		if item.ParentId == "" { // append only parent cartItems
			arr = append(arr, item)
		}
	}

	data.Items = arr
}

func (data *Cart) SetCustomPrices() (statusCode int, err error) {
	items := data.Items
	rpids := []string{}
	for _, item := range items {
		rpid := item.RelatedProductId
		if rpid != "" {
			rpids = append(rpids, rpid)
		}
	}

	if len(rpids) > 0 {
		// get all related products custom price for all main cart item products
		relatedProducts, statusCode, err := rp.FindMany(
			m.BsonMap{
				"_id": m.BsonMap{"$in": rpids},
			},
			m.BsonMap{
				"customPrice": 1,
				"status":      1,
			},
			&h.SortPagination{Limit: 99999},
		)
		if err != nil {
			return statusCode, err
		}

		priceModMap := map[string]*rp.CustomPrice{}
		for _, rp := range relatedProducts {
			if rp.Status == "ACTIVE" {
				cp := rp.CustomPrice
				if cp != nil {
					priceModMap[rp.ID.(string)] = cp
				}
			}
		}

		for i := range items {
			rpid := items[i].RelatedProductId
			if rpid != "" {
				// default the price to zero, because add ons can be free
				bp, tax, p, dc := 0.0, 0.0, 0.0, 0.0

				cp := priceModMap[rpid]
				if cp != nil {
					bp = cp.BasePrice
					tax = cp.Tax
					p = cp.Price
					dc = cp.DiscountComputation
					// if there is set price but there is no tax, recompute for zatca
					if p != 0 && tax == 0 {
						tax = 15
						bp = h.GetMonetaryValue(p / 1.15)
					}
				}
				items[i].Product.BasePrice = bp
				items[i].Product.Tax = tax
				items[i].Product.Price = p
				items[i].Product.DiscountComputation = dc
			}
		}
	}

	data.Items = items

	return statusCode, err
}

func (data *Cart) GetItems(includeProductData bool, productProjection ...m.BsonMap) (statusCode int, err error) {
	items, statusCode, err := ci.FindMany(
		m.BsonMap{
			"cartId": fmt.Sprint(data.ID),
		},
		nil, // default projection is _id, productId, variantId, quantity
		&h.SortPagination{
			SortOrder: "asc",
			Limit:     99999,
		},
	)

	if err != nil {
		return statusCode, err
	}

	if includeProductData && len(items) > 0 {
		bid := data.BranchId
		pids := []string{}
		for _, item := range items {
			pids = append(pids, item.ProductId)
		}
		var pproj m.BsonMap
		isCheckout := false
		if len(productProjection) > 0 && productProjection[0] != nil { // only in checkout a custom projection is passed
			pproj = productProjection[0]
			isCheckout = true
		}
		// attach all product data
		pMap, err := p.FindProductsWithCompleteData(bid, pids, pproj)
		if err != nil {
			return 500, err
		}

		// then assign to each cart item
		for i, item := range items {
			prd := GetCorespondingProduct(pMap, item.ProductId, item.VariantId, isCheckout)
			items[i].Product = &prd
		}
	}

	data.Items = items

	return statusCode, err
}

func (data *Cart) ClearItems() (statusCode int, err error) {
	statusCode = 200 // set default
	_, err = data.GetItems(false)
	if err == nil {
		// collate ids
		items := data.Items
		data.Items = nil // clear
		if len(items) > 0 {
			ids := []string{}
			for _, i := range items {
				ids = append(ids, fmt.Sprint(i.ID))
			}
			if len(ids) > 0 {
				return ci.DeleteMany(ids)
			}
		}
	}

	return statusCode, err
}

func (data *Cart) ClearMenuItems() (statusCode int, err error) {
	statusCode = 200 // set default
	response, err := RawQuery(m.QueryData{
		Raw: "DELETE FROM menu_cart_items WHERE cartId = $cartId0 RETURNING META().id;",
		Values: m.BsonMap{
			"cartId0": data.ID,
		},
	})

	return response.StatusCode, err
}

func Set(user u.Payload) Cart {
	bIds := user.GetBranchesStringArray()
	data := Cart{
		UserId:    user.ID,
		ProjectId: user.ProjectId,
		Status:    "ACTIVE", // needed for creation of new cart
	}
	if len(bIds) > 0 {
		data.BranchId = bIds[0]
	}

	return data
}

func (data *Cart) Get() (statusCode int, err error) {
	// get the latest cart by userId
	res, statusCode, err := FindOne(
		h.StructToMap(data, "json", true),
		m.BsonMap{
			"_id":      1,
			"branchId": 1,
		},
	)

	if err != nil {
		return statusCode, err
	}

	if res.ID != nil {
		*data = res
	} else {
		// insert new
		statusCode, err = data.Insert()
		if err != nil {
			return statusCode, err
		}
	}

	return statusCode, err
}

func (data *Cart) Clear() (statusCode int, err error) {
	statusCode, err = data.Get()
	if err != nil {
		return statusCode, err
	}

	return data.ClearItems()
}

func GetChildrenMap(items []ci.CartItem) map[string]bool {
	temp := map[string]bool{}
	for _, i := range items {
		rpid := i.RelatedProductId
		if rpid != "" {
			temp[rpid] = true
		}
	}

	return temp
}

func (data Cart) ValidateStocks(item *ci.CartItem) (err error) {
	quantity := *item.Quantity
	currentQuantity := 0
	totalQuantity := 0
	newQuantity := 0
	newTotalQuantity := 0
	ID := item.ID
	if ID != nil { // if update cart item, need to get productId, variantId, childrenMap first to get total quantity added to cart
		proj := m.BsonMap{ // projection
			"_id":         1,
			"productId":   1,
			"variantId":   1,
			"childrenMap": 1,
		}

		cf := "META(a).id"
		arr := m.HandleProjection(&proj)
		arr = append(arr, "`children`")

		where, values := m.HandleOperators(m.BsonMap{"_id": ID}, 0)
		whereStmt := ""
		if len(where) > 0 {
			whereStmt = "WHERE " + strings.Join(where, " AND ")
		}
		values["quantity0"] = quantity
		values["isUpdate0"] = true

		childrenStmt := "LET `children` = (SELECT b.`productId`, b.`variantId`, b.`relatedProductId`, $quantity0 AS `quantity`, $isUpdate0 AS `isUpdate` FROM cart_items as b WHERE b.`parentId` = " + cf + " ORDER BY b.`createdAt` ASC LIMIT 9999 OFFSET 0)"

		sql := strings.Join(
			[]string{
				"SELECT", strings.Join(arr, ", "),
				"FROM",
				"cart_items AS a",
				childrenStmt,
				whereStmt,
			},
			" ",
		)
		response, err := RawQuery(m.QueryData{
			Raw:        sql,
			Values:     values,
			CountField: cf, // need to add countField to return only one
		})
		if err == nil {
			temp, err := ci.UnmarshalResponse(response)
			if err == nil {
				// update data
				item.ProductId = temp.ProductId
				item.VariantId = temp.VariantId
				item.ChildrenMap = temp.ChildrenMap
				item.Children = temp.Children
			} else {
				return errors.New("failed to retrieve cart item")
			}
		} else {
			return errors.New("failed to retrieve cart item")
		}
	}

	childrenMap := GetChildrenMap(item.Children)
	item.ChildrenMap = childrenMap
	prid := item.ProductId
	// get cart items first to check if already added in the cart
	filter := m.BsonMap{
		"cartId":    data.ID,
		"productId": prid,
	}
	vid := item.VariantId
	if vid != "" {
		filter["variantId"] = vid
	}
	pid := item.ParentId
	items, sc, err := ci.FindMany(
		filter,
		m.BsonMap{ // projection
			"_id":         1,
			"productId":   1,
			"variantId":   1,
			"quantity":    1,
			"parentId":    1,
			"childrenMap": 1,
		},
		&h.SortPagination{
			Limit: 9999,
		},
	)

	temp := ci.CartItem{}
	// meaning cart items exist
	if err == nil && sc == 200 {
		for _, i := range items {
			totalQuantity += *i.Quantity // sum the added quantities
			if i.ParentId == pid {       // if pid is empty, then it is main cart item and not child cart item
				// check if cart item with the same children already exists
				icm := i.ChildrenMap
				if icm == nil { // set childrenMap as empty map if no set for DeepEqual to work
					icm = map[string]bool{}
				}
				if reflect.DeepEqual(childrenMap, icm) {
					temp = i
				}
			}
		}

		tid := temp.ID
		if tid != nil {
			tpid := temp.ProductId
			tvid := temp.VariantId
			item.ID = tid // set the ID for update cart item only
			item.ProductId = tpid
			item.VariantId = tvid
			currentQuantity = *temp.Quantity
			prid = tpid
			vid = tvid
		}
	}

	// if update quantity by cart item ID and not found
	if item.ID != nil && temp.ID == nil {
		return errors.New("failed to retrieve cart item")
	}

	if item.IsUpdate {
		// if update, set the quantity to the passed request quantity
		newQuantity = quantity
		// set new total quantity by decreasing the total quantity by the current quantity then add the new quantity
		newTotalQuantity = (totalQuantity - currentQuantity) + quantity
	} else {
		// add the current quantity with the request quantity
		newQuantity = currentQuantity + quantity // currentQuantity will still be zero if item is not yet existing
		newTotalQuantity = newQuantity
	}

	bid := item.BranchId
	// get product data first to check min max
	arr, err := p.FindWithVariantsAndStocks(
		m.BsonMap{
			"_id":       prid,
			"branchIds": bid, // make use of branchIds filter instead to be used as branch stock filter, see p.list
			"projectId": data.ProjectId,
			"status":    m.BsonMap{"$in": []string{"ACTIVE", "INACTIVE"}},
		},
		m.BsonMap{
			"name":                1,
			"maxOrder":            1,
			"minOrder":            1,
			"outOfStockBehaviour": 1,
			"projectId":           1,
			"hasVariants":         1,
		},
		nil,
	)

	if err != nil {
		return err
	}

	product := p.Product{}
	if len(arr) > 0 {
		product = arr[0]
		// process variants price and stocks if has variants
		product.AssignStocks(true)
	} else {
		return errors.New("product is not available")
	}

	// check if product exists under project of cart
	// if product.ProjectId != data.ProjectId {
	// 	return errors.New(product.Name + " does not exist")
	// }

	// check if product has variants and no variantId is passed
	if h.IsTrue(product.HasVariants) && vid == "" {
		return errors.New(product.Name + " requires a variant")
	}

	variantsMap := product.VariantsMap
	if vid != "" {
		v := variantsMap[vid]
		if v != nil {
			// if found, update main product data for next validation steps
			product.MinOrder = v.MinOrder
			product.MaxOrder = v.MaxOrder
			product.Stocks = v.Stocks
			product.TrackQuantity = v.TrackQuantity
			product.LowStockLimit = v.LowStockLimit
			product.Status = v.Status
			// append the variant
			product.Variants = []p.ProductVariant{*v}
		} else {
			return errors.New("chosen variant for " + product.Name + " does not exist")
		}
	}

	// make use of cartItem to get product name and variant name
	pname := getProductName(ci.CartItem{VariantId: vid, Product: &product})

	// check if disabled
	if product.Status == "INACTIVE" {
		return errors.New(pname + " is not available")
	}

	// validate min
	min := product.MinOrder
	if min != nil && *min != 0 {
		val := *min
		if newQuantity < val {
			if currentQuantity == 0 { // meaning add to cart
				// change to min number of order
				newQuantity = val
				newTotalQuantity = newQuantity
			} else { // meaning updating cart item quantity
				return errors.New(pname + " minimum allowed quantity is " + fmt.Sprint(val))
			}
		}
	}

	// validate max
	max := product.MaxOrder
	if max != nil && *max != 0 {
		val := *max
		if newTotalQuantity > val {
			if currentQuantity == 0 { // meaning add to cart
				// change to max number of order
				newQuantity = val
				newTotalQuantity = newQuantity
			} else { // meaning updating cart item quantity
				return errors.New(pname + " maximum available quantity is " + fmt.Sprint(val))
			}
		}
	}

	// then validate stocks
	oosb := strings.ToLower(product.OutOfStockBehaviour)
	if h.IsTrue(product.TrackQuantity) {
		totalRemaining := *product.Stocks
		if oosb != "allow checkout" {
			if totalRemaining == 0 {
				return errors.New(pname + " is out of stock")
			}
			if newTotalQuantity > totalRemaining {
				return errors.New(pname + " does not have enough stocks (" + fmt.Sprint(totalRemaining) + " remaining)")
			}
		}
	}

	// then get stocks
	// stocksFilter := m.BsonMap{
	// 	"branchId":  bid,
	// 	"productId": item.ProductId,
	// 	"status":    "ACTIVE",
	// }
	// if vid != "" {
	// 	stocksFilter["variantId"] = vid
	// }
	// response, err := bs.Raw(
	// 	stocksFilter,
	// 	m.BsonMap{
	// 		"name":           1,
	// 		"trackQuantity":  1,
	// 		"totalRemaining": 1,
	// 	},
	// 	nil,
	// )
	// if err != nil {
	// 	return err
	// }

	// if response.StatusCode != 200 {
	// 	return errors.New("failed to retrieve stocks")
	// }

	// arr, err := bs.UnmarshalMany(response)
	// if err != nil {
	// 	return err
	// }

	// // validate stocks
	// if len(arr) > 0 {
	// 	oosb := strings.ToLower(product.OutOfStockBehaviour)
	// 	stocks := arr[0]
	// 	if *stocks.TrackQuantity {
	// 		totalRemaining := *stocks.TotalRemaining
	// 		if oosb != "allow checkout" {
	// 			if totalRemaining == 0 {
	// 				return errors.New(stocks.Name + " is out of stock")
	// 			}
	// 			if newQuantity > totalRemaining {
	// 				return errors.New(stocks.Name + " does not have enough stocks (" + fmt.Sprint(totalRemaining) + " remaining)")
	// 			}
	// 		}
	// 	}
	// } else {
	// 	return errors.New("failed to retrieve stocks")
	// }

	item.Quantity = &newQuantity

	return err
}

// func h.GetMonetaryValue(value float64) float64 {
// 	return math.Round(value*100) / 100
// }

func (data *Cart) ComputeSummary(remapItems ...bool) {
	data.SetCustomPrices()

	items := data.Items
	sales, tax, discount, total := 0.0, 0.0, 0.0, 0.0
	for i, item := range items {
		quantity := float64(*item.Quantity)
		product := item.Product
		if product != nil {
			basePrice := product.BasePrice // base price without tax

			priceTax := product.Tax / 100                      // tax must be set on CMS to 15%
			discountValue := product.DiscountComputation / 100 // will be set on CMS

			// need to round upto 2 decimal places
			t := h.GetMonetaryValue(basePrice * priceTax)      // tax amount
			d := h.GetMonetaryValue(basePrice * discountValue) // discount amount

			// multiply values by quantity
			s := basePrice * quantity
			t *= quantity
			d *= quantity
			itemTotal := (s + t) - d

			// then add up to summary
			sales += s
			tax += t
			discount += d
			total += itemTotal

			// update total price for cart item
			items[i].TotalPrice = h.GetMonetaryValue(itemTotal)
		}
	}
	data.Items = items

	data.Summary = &Summary{
		TaxableSales: h.GetMonetaryValue(sales),
		TaxAmount:    h.GetMonetaryValue(tax),
		Discount:     h.GetMonetaryValue(discount),
		TotalAmount:  h.GetMonetaryValue(total),
	}

	if len(remapItems) > 0 && !remapItems[0] {
		// if set to not remap items, do nothing
		// set as false in checkout
	} else { // default is to remap
		data.RemapItems()
	}
}

func (data *Cart) ComputeMenuSummary() {
	items := data.MenuItems
	sales, tax, discount, total := 0.0, 0.0, 0.0, 0.0
	for i, item := range items {
		quantity := float64(*item.Quantity)
		menu := item.Menu
		itemTotal := 0.0
		if menu != nil {
			basePrice := menu.BasePrice // base price without tax

			priceTax := menu.Tax / 100                      // tax must be set on CMS to 15%
			discountValue := menu.DiscountComputation / 100 // will be set on CMS

			// need to round upto 2 decimal places
			t := h.GetMonetaryValue(basePrice * priceTax)      // tax amount
			d := h.GetMonetaryValue(basePrice * discountValue) // discount amount

			// multiply values by quantity
			s := basePrice * quantity
			t *= quantity
			d *= quantity
			itemTotal = (s + t) - d

			// then add up to summary
			sales += s
			tax += t
			discount += d

			// update total price for cart item
			items[i].TotalPrice = h.GetMonetaryValue(itemTotal)
		}
		for j, cr := range item.CustomRecipes {
			// since zatca requires vat even on add ons, need to set tax and base price for each
			// get 15% tax from price
			cr.ComputeAmounts(quantity)
			items[i].CustomRecipes[j] = cr

			// totalPrice := cr.Price * float64(quantity)
			// items[i].CustomRecipes[j].TotalPrice = h.GetMonetaryValue(totalPrice)
			// sales += totalPrice     // increase subtotal, no tax settings in CMS
			// itemTotal += totalPrice // increase total

			s := cr.BasePrice * quantity
			sales += s
			tax += cr.TaxAmount * quantity
			itemTotal += cr.TotalPrice
		}
		for j, rr := range item.RelatedRecipes {
			// since zatca requires vat even on add ons, need to set tax and base price for each
			// get 15% tax from price
			rr.ComputeAmounts(quantity)
			items[i].RelatedRecipes[j] = rr

			// totalPrice := rr.Price * float64(quantity)
			// items[i].RelatedRecipes[j].TotalPrice = h.GetMonetaryValue(totalPrice)
			// sales += totalPrice     // increase subtotal, no tax settings in CMS
			// itemTotal += totalPrice // increase total

			sales += rr.BasePrice * quantity
			tax += rr.TaxAmount * quantity
			itemTotal += rr.TotalPrice
		}

		total += itemTotal

		items[i].SumPrice = h.GetMonetaryValue(itemTotal)
	}
	data.MenuItems = items

	data.Summary = &Summary{
		TaxableSales: h.GetMonetaryValue(sales),
		TaxAmount:    h.GetMonetaryValue(tax),
		Discount:     h.GetMonetaryValue(discount),
		TotalAmount:  h.GetMonetaryValue(total),
	}
}

func (data Cart) ValidateProducts() (err error) {
	for _, item := range data.Items {
		pid := item.ProductId
		if pid != "" {
			product := item.Product
			if product != nil {
				// check if product exists under project of cart
				if product.ProjectId != data.ProjectId {
					return errors.New(product.Name + " does not exist")
				}
			}
		}
	}

	return nil
}

func getProductName(item ci.CartItem) string {
	name := item.ProductId
	product := item.Product
	if product != nil {
		name = product.Name
		if item.VariantId != "" { // meaning product variant
			name += " (" + p.GetVariantString(product.Variants) + ")"
		}
	}

	return name
}

func (data Cart) ValidateCheckout() (err error) {
	items := data.Items
	// validate quantity and stocks
	// get total quantity per product first
	quantityMap := map[string]int{}
	for _, item := range items {
		quantityMap[item.ProductId+":"+item.VariantId] += *item.Quantity
	}
	for _, item := range items {
		product := item.Product
		if product == nil {
			return errors.New("Product data for item " + item.ProductId + " not found")
		}

		// check quantity first
		quantity := *item.Quantity
		pname := getProductName(item)

		// check if disabled
		if product.Status == "INACTIVE" {
			return errors.New(pname + " is not available")
		}

		min := product.MinOrder
		if min != nil && *min != 0 {
			val := *min
			if quantity < val {
				return errors.New(pname + " has a minimum order of " + fmt.Sprint(val))
			}
		}

		quantity = quantityMap[item.ProductId+":"+item.VariantId] // set the total quantity
		max := product.MaxOrder
		if min != nil && *max != 0 {
			val := *max
			if quantity > val {
				return errors.New(pname + " has a maximum order of " + fmt.Sprint(val))
			}
		}

		// then check stocks
		if h.IsTrue(product.TrackQuantity) {
			oosb := strings.ToLower(product.OutOfStockBehaviour)
			totalRemaining := *product.Stocks
			if oosb != "allow checkout" {
				if totalRemaining == 0 {
					return errors.New(pname + " is out of stock")
				}
				if quantity > totalRemaining {
					return errors.New(pname + " does not have enough stocks (" + fmt.Sprint(totalRemaining) + " remaining)")
				}
			}
		}
	}

	return nil
}

func (data *Cart) ValidateLoyaltyPoints(userId, projectId string, loyaltyPoints float64) (bool, error) {
	if userId != "" && loyaltyPoints > 0 {
		// get loyalty membership first
		loymem, _, err := lm.FindOne(
			m.BsonMap{
				"userId":    userId,
				"projectId": projectId,
			},
			nil,
		)
		if err == nil {
			if loymem.ID != nil {
				points := loymem.Points
				if points == nil {
					return true, errors.New("user does not have loyalty points yet")
				}
				currentPoints := *points
				pointsToUse := int(loyaltyPoints)
				if pointsToUse > currentPoints {
					return true, errors.New("user does not have enough loyalty points (Excess of " + fmt.Sprint(pointsToUse-currentPoints) + " points)")
				}

				summary := data.Summary
				totalAmount := summary.TotalAmount
				if loyaltyPoints > totalAmount {
					return true, errors.New("loyalty points must not be higher than the order total amount. An excess of " + fmt.Sprint(h.GetMonetaryValue(loyaltyPoints-totalAmount)) + ".")
				}
				summary.TotalAmount -= loyaltyPoints
				data.Summary = summary

				return true, nil
			}
			return true, errors.New("loyalty membership not found")
		}

		return true, err
	}

	return false, nil
}

// need to put it here since order service imports cart service
// but supposedly this should be on order service
func RawQuery(queryData m.QueryData) (response s.Response, err error) {
	mod := "orders"
	return (s.Request{
		Uri:    cfg.Services[mod] + "/api/v1/" + mod + "/raw-query",
		Method: "POST",
		Body:   queryData,
	}).Consume()
}

func (data *Cart) GetMenuItemsOnly(menuIds []string, items []mci.MenuCartItem, cartItem *mci.MenuCartItem, remap bool, doNotClear bool) {
	arr, sc, err := mn.List(m.BsonMap{
		"_id":       menuIds,
		"branchIds": data.BranchId, // needed for raw mats stocks filtering
	}, nil, nil)
	if err == nil && sc == 200 {
		// create menu map to reassign to each cart item
		menusMap := map[string]mn.Menu{}
		for _, a := range arr {
			mnid := a.ID.(string)
			menusMap[mnid] = a
		}
		for i := range items {
			menuId := items[i].MenuId
			menu := menusMap[menuId]
			if menu.ID != nil {
				if remap {
					recipesMap := menu.GetRecipeMap()
					for j, cr := range items[i].CustomRecipes {
						crid := cr.ID.(string)
						rcp := recipesMap[crid]
						if rcp != nil {
							// temp := mn.Recipe{}
							// h.Copy(*rcp, &temp)     // copy to a new holdewr to not change any value since rcp is a pointer
							// temp.RawMaterials = nil // always empty
							crvid := cr.VariantId
							if crvid != "" {
								for _, v := range rcp.Variants {
									if v.ID.(string) == crvid {
										v.ID = crid
										v.Name = rcp.Name
										v.VariantId = crvid
										v.VariantRawMaterials = nil
										if v.Image == nil {
											v.Image = rcp.Image
										}

										// temp.VariantId = crvid                         // then set the variant id
										// temp.Price = v.Price                           // set price
										// temp.Details = v.Details                       // set variant details
										// temp.DetailsTranslation = v.DetailsTranslation // set variant details
										// temp.Variants = nil                        // empty raw mats
										items[i].CustomRecipes[j] = v
										break
									}
								}
							} else {
								// this code block more likely wont be triggered since price is not saved on cartItem customRecipes
								// temp.Price = cr.Price
								// items[i].CustomRecipes[j] = temp
							}
						}
					}
					relatedRecipesMap := menu.GetRelatedRecipeMap()
					for j, rr := range items[i].RelatedRecipes {
						rrid := rr.ID.(string)
						rrcp := relatedRecipesMap[rrid]
						if rrcp != nil {
							temp := mn.Recipe{}
							h.Copy(*rrcp, &temp)    // copy to a new holdewr to not change any value since rcp is a pointer
							temp.RawMaterials = nil // always empty
							rrvid := rr.VariantId
							if rrvid != "" {
								for _, v := range rrcp.Variants {
									if v.ID.(string) == rrvid {
										temp.VariantId = rrvid // then set the variant id
										if v.Image != nil {
											temp.Image = v.Image
										}
										// temp.Price = v.Price    // do not set price based on recipe variant since custom price is set on relatedRecipe of a menu
										temp.Details = v.Details                       // set variant details
										temp.DetailsTranslation = v.DetailsTranslation // set variant details
										items[i].RelatedRecipes[j] = temp
										break
									}
								}
							} else {
								items[i].RelatedRecipes[j] = temp
							}
						}
					}
					if !doNotClear {
						menu.Recipes = nil        // empty
						menu.RelatedRecipes = nil // empty too
					}
					items[i].CustomRecipesMap = nil  // empty
					items[i].RelatedRecipesMap = nil // empty
				}
				items[i].Menu = &menu
			}
			// if update cart item
			if cartItem != nil && cartItem.ID != nil && cartItem.ID == items[i].ID {
				*cartItem = items[i]
			}
		}

		data.MenuItems = items
		if cartItem != nil && cartItem.ID == nil { // if called from add to cart
			// append the corresponding menu
			menu := menusMap[cartItem.MenuId]
			if menu.ID != nil {
				cartItem.Menu = &menu
			}
		}
	}
}

func (data *Cart) GetMenuItems(cartItem *mci.MenuCartItem, remap bool, doNotClearMenuData ...bool) (int, error) {
	doNotClear := false
	if len(doNotClearMenuData) > 0 {
		doNotClear = doNotClearMenuData[0]
	}
	// get all cart items to validate stocks of each raw mats
	items, sc, err := mci.FindMany(
		m.BsonMap{
			"cartId": data.ID,
		},
		nil,
		&h.SortPagination{
			SortOrder: "asc",
			Limit:     9999,
		},
	)
	if err != nil {
		return sc, err
	}

	menuIds := []string{}
	for _, i := range items {
		menuIds = append(menuIds, i.MenuId)
	}
	if cartItem != nil && cartItem.ID == nil { // if called from add to cart
		// include also the cartitem menuid
		menuIds = append(menuIds, cartItem.MenuId)
	}
	if len(menuIds) > 0 {
		data.GetMenuItemsOnly(menuIds, items, cartItem, remap, doNotClear)
	}

	return sc, nil
}

func GetProductsQuantity(menu mn.Menu, cartItem mci.MenuCartItem, productsName map[string]string, productsQuantity, productsStocks, productsQuantityRelatedRecipe map[string]int) (map[string]int, map[string]int, map[string]int) {
	quantity := h.Int(cartItem.Quantity)
	customRecipesVariantMap := cartItem.GetCustomRecipesVariantMap()
	// get the products quantity to be added to products of current menu items in cart
	for _, rcp := range menu.Recipes {
		rcpq := h.Int(rcp.Quantity)
		if rcpq == 0 {
			rcpq = 1 // set default count
		}
		// if recipe has variants, get the variantId from customRecipes
		// if does not exist in customRecipes, get the variant with 0 price
		variants := rcp.Variants
		if len(variants) > 0 {
			crvid := customRecipesVariantMap[rcp.ID.(string)]
			if crvid != "" { // meaning recipe exists in customRecipes
				for _, v := range variants {
					if v.ID.(string) == crvid {
						for _, rm := range v.VariantRawMaterials {
							if h.IsTrue(rm.TrackQuantity) {
								rmq := rm.Quantity
								if rmq == 0 {
									rmq = 1 // set default count
								}
								key := rm.ProductId + Separator + rm.VariantId
								productsQuantity[key] += (quantity * rcpq * rmq)
								productsStocks[key] = rm.TotalRemaining // set the current stocks of the raw mats
								productsName[key] = rm.Name
								if rm.VariantId != "" {
									productsName[key] += " (" + p.GetVariantString([]p.ProductVariant{{Details: rm.Details}}) + ")"
								}
							}
						}
						break
					}
				}
			} else { // not included on customRecipes
				for _, v := range variants {
					if v.Price == 0 { // meaning the original included recipe variant to the menu
						for _, rm := range v.VariantRawMaterials {
							if h.IsTrue(rm.TrackQuantity) {
								rmq := rm.Quantity
								if rmq == 0 {
									rmq = 1 // set default count
								}
								key := rm.ProductId + Separator + rm.VariantId
								productsQuantity[key] += (quantity * rcpq * rmq)
								productsStocks[key] = rm.TotalRemaining // set the current stocks of the raw mats
								productsName[key] = rm.Name
								if rm.VariantId != "" {
									productsName[key] += " (" + p.GetVariantString([]p.ProductVariant{{Details: rm.Details}}) + ")"
								}
							}
						}
						break
					}
				}
			}
		} else {
			for _, rm := range rcp.RawMaterials {
				if h.IsTrue(rm.TrackQuantity) {
					rmq := rm.Quantity
					if rmq == 0 {
						rmq = 1 // set default count
					}
					key := rm.ProductId + Separator + rm.VariantId
					productsQuantity[key] += (quantity * rcpq * rmq)
					productsStocks[key] = rm.TotalRemaining // set the current stocks of the raw mats
					productsName[key] = rm.Name
					if rm.VariantId != "" {
						productsName[key] += " (" + p.GetVariantString([]p.ProductVariant{{Details: rm.Details}}) + ")"
					}

				}
			}
		}
	}

	relatedRecipesMap := menu.GetRelatedRecipeMap()
	for _, rr := range cartItem.RelatedRecipes {
		rcpq := h.Int(rr.Quantity)
		if rcpq == 0 {
			rcpq = 1 // set default count
		}
		rrid := rr.ID.(string)
		rr := relatedRecipesMap[rrid]
		if rr != nil {
			variants := rr.Variants
			rrvid := rr.VariantId // variantId is saved along with recipeId on cartItem relatedRecipes
			if len(variants) > 0 && rrvid != "" {
				for _, v := range variants {
					if v.ID.(string) == rrvid {
						for _, rm := range v.VariantRawMaterials {
							if h.IsTrue(rm.TrackQuantity) {
								rmq := rm.Quantity
								if rmq == 0 {
									rmq = 1 // set default count
								}
								key := rm.ProductId + Separator + rm.VariantId
								if productsQuantityRelatedRecipe != nil {
									productsQuantityRelatedRecipe[key] += (quantity * rcpq * rmq)
								} else {
									productsQuantity[key] += (quantity * rmq)
								}
								productsStocks[key] = rm.TotalRemaining // set the current stocks of the raw mats
							}
						}
						break
					}
				}
			} else {
				for _, rm := range rr.RawMaterials {
					if h.IsTrue(rm.TrackQuantity) {
						rmq := rm.Quantity
						if rmq == 0 {
							rmq = 1 // set default count
						}
						key := rm.ProductId + Separator + rm.VariantId
						if productsQuantityRelatedRecipe != nil {
							productsQuantityRelatedRecipe[key] += (quantity * rcpq * rmq)
						} else {
							productsQuantity[key] += (quantity * rmq)
						}
						productsStocks[key] = rm.TotalRemaining // set the current stocks of the raw mats
					}
				}
			}
		}
	}
	return productsQuantity, productsStocks, productsQuantityRelatedRecipe
}

func (data Cart) ValidateMenuAvailability(cartItem *mci.MenuCartItem, isCheckout bool) error {
	quantity := h.Int(cartItem.Quantity)
	totalQuantity := quantity

	if !isCheckout {
		// get all cart items to validate stocks of each raw mats
		// attaches complete menu data per cart item
		data.GetMenuItems(cartItem, false)
	}

	ciid := cartItem.ID
	if ciid != nil { // if update cart item, get the change in quantity
		totalQuantity -= h.Int(cartItem.Quantity)
	}

	// totalQuantity now holds the changed quantity if update
	if totalQuantity > 0 { // meaning the quanity is increased if update, or add to cart
		cartProductsQuantity := map[string]int{}
		productsStocks := map[string]int{}
		productsName := map[string]string{}

		temp := mci.MenuCartItem{}

		cartItemProductsQuantity := map[string]int{}
		cartItemRelatedRecipeProductsQuantity := map[string]int{}
		// load the menu data including all recipe raw mats stocks
		// then validate availability and collate total product quantities to be added
		menu := mn.Menu{}
		ciMenu := cartItem.Menu
		if ciMenu != nil {
			menu = *ciMenu
			tempArr := []mn.Menu{menu}
			mn.ValidateAvailability(&tempArr) // append availability for main menu and related recipes
			temp := tempArr[0]
			name := temp.Name
			if !h.IsTrue(temp.IsAvailable) {
				return errors.New(name + " is not available")
			}

			recipesMap := temp.GetRecipeMap()
			for i, cr := range cartItem.CustomRecipes {
				rcpid := cr.ID.(string)
				rcp := recipesMap[rcpid]
				if rcp != nil {
					// check if whole recipe is available
					if !h.IsTrue(rcp.IsAvailable) {
						return errors.New(rcp.Name + " is not available")
					}
					// if the whole recipe is available but has variant
					// check variant if available
					crvid := cr.VariantId
					if crvid != "" {
						for _, v := range rcp.Variants {
							if v.ID.(string) == crvid {
								if !h.IsTrue(v.IsAvailable) {
									return errors.New(rcp.Name + " (" + p.GetVariantString([]p.ProductVariant{{Details: v.Details}}) + ") is not available")
								}
								break
							}
						}
					}
				} else {
					return errors.New("upgrade at index " + fmt.Sprint(i) + " cannot be added with " + name)
				}
			}

			relatedRecipesMap := temp.GetRelatedRecipeMap()
			for i, rr := range cartItem.RelatedRecipes {
				rrid := rr.ID.(string)
				rr := relatedRecipesMap[rrid]
				if rr != nil {
					// check if whole recipe is available
					if !h.IsTrue(rr.IsAvailable) {
						return errors.New(rr.Name + " is not available")
					}
					// if the whole recipe is available but has variant
					// check variant if available
					crvid := rr.VariantId
					if crvid != "" {
						for _, v := range rr.Variants {
							if v.ID.(string) == crvid {
								if !h.IsTrue(v.IsAvailable) {
									return errors.New(rr.Name + " (" + p.GetVariantString([]p.ProductVariant{{Details: v.Details}}) + ") is not available")
								}
								break
							}
						}
					}
				} else {
					return errors.New("index " + fmt.Sprint(i) + " cannot be added with " + name)
				}
			}

			// get the products quantity to be added to products of current menu items in cart
			cartItemProductsQuantity, productsStocks, _ = GetProductsQuantity(temp, *cartItem, productsName, cartItemProductsQuantity, productsStocks, cartItemRelatedRecipeProductsQuantity)
		}

		// accumulate total recipe raw materials quantity for all menus included in cart
		for _, i := range data.MenuItems {
			if ciid != nil && i.ID == ciid {
				temp = i
				totalQuantity += h.Int(i.Quantity)
			}
			menu := i.Menu
			if menu != nil {
				cartProductsQuantity, productsStocks, _ = GetProductsQuantity(*menu, i, productsName, cartProductsQuantity, productsStocks, nil)
			}
		}

		// if update quantity by cart item ID and not found
		if ciid != nil && temp.ID == nil {
			return errors.New("failed to retrieve cart item")
		}

		// then validate the resulting new stocks when the menu is added to cart:
		for key, count := range cartItemProductsQuantity {
			totalRemaining := productsStocks[key]
			currentQuantityInCart := cartProductsQuantity[key]
			// if product quantities from cart + new cart item product quantities will be more than vaialable stocks
			if totalRemaining < count+currentQuantityInCart {
				return errors.New(
					productsName[key] + " stocks is not enough to make " + menu.Name + ". (" +
						fmt.Sprint(totalRemaining) + " remaining, " +
						fmt.Sprint(currentQuantityInCart) + " currently reserved in cart, " +
						fmt.Sprint(count) + " will be added)")
			}
		}

		// then validate the addons or related recipe if there is any
		relatedRecipesProductsQuantity := map[string]int{}
		for _, rr := range cartItem.RelatedRecipes {
			rcpq := h.Int(rr.Quantity)
			if rcpq == 0 {
				rcpq = 1 // set default count
			}
			for _, rm := range rr.RawMaterials {
				if h.IsTrue(rm.TrackQuantity) {
					key := rm.ProductId + Separator + rm.VariantId
					totalRemaining := productsStocks[key]
					currentQuantityInCart := cartProductsQuantity[key]
					quantityToBeAddedByMainMenu := cartItemProductsQuantity[key]
					alreadyAddedQuantityByOtherRelatedRecipe := relatedRecipesProductsQuantity[key]
					toBeAddedQuantity := quantity * rcpq * rm.Quantity
					if totalRemaining < toBeAddedQuantity+alreadyAddedQuantityByOtherRelatedRecipe+quantityToBeAddedByMainMenu+currentQuantityInCart {
						return errors.New(
							"failed to add " + rr.Name +
								productsName[key] + " stocks is not enough. (" +
								fmt.Sprint(totalRemaining) + " remaining, " +
								fmt.Sprint(currentQuantityInCart) + " currently reserved in cart, " +
								fmt.Sprint(quantityToBeAddedByMainMenu) + " will be added)")
					}
					relatedRecipesProductsQuantity[key] += toBeAddedQuantity // add to accumulating count
				}
			}
		}

		// if cart item ID is not passed
		if ciid == nil {
			// try to get the existing cart item with the same data
			cartItem.GetCustomRecipesMap()
			cartItem.GetRelatedRecipesMap()
			crm := cartItem.CustomRecipesMap
			rrm := cartItem.RelatedRecipesMap
			for _, i := range data.MenuItems {
				icrm := i.CustomRecipesMap
				if icrm == nil { // set CustomRecipesMap as empty map if no set for DeepEqual to work
					icrm = map[string]bool{}
				}
				irrm := i.RelatedRecipesMap
				if irrm == nil { // set CustomRecipesMap as empty map if no set for DeepEqual to work
					irrm = map[string]bool{}
				}
				if cartItem.MenuId == i.MenuId && reflect.DeepEqual(icrm, crm) && reflect.DeepEqual(irrm, rrm) {
					*cartItem = i
					totalQuantity += h.Int(i.Quantity)
					break
				}
			}
		} else {
			*cartItem = temp
		}
	} else { // quantity is decreased, no need for validation if quantity decreased
		totalQuantity = quantity
	}

	if !isCheckout { // no need to update quantity if chceking checkout
		cartItem.Quantity = &totalQuantity
	}

	return nil
}

func (data Cart) ValidateMenuCheckout() error {
	// create an empty cart
	temp := Cart{}
	h.Copy(data, &temp)
	temp.MenuItems = nil

	// then add cart items of the real cart one by one to validate stocks for each
	items := data.MenuItems
	for i := range items {
		tempItem := mci.MenuCartItem{}
		h.Copy(items[i], &tempItem)
		tempItem.ID = nil // empty ID to replicate add new item to cart
		err := temp.ValidateMenuAvailability(&tempItem, true)
		if err != nil {
			return err
		}
		// if no error, append the real cart item to the temp cart
		temp.MenuItems = append(temp.MenuItems, items[i])
	}

	return nil
}
