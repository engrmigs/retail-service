package cart

import (
	"errors"
	"fmt"
	"time"

	"github.com/kataras/iris/v12"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"

	ctr "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers"
	c "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/cart"
	mod "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/cart_item"
	p "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/product"
	u "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/user"
	_ "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/views/base"
	_ "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/views/common"
)

func ProceedProcess(ctx iris.Context, data mod.CartItem) (*c.Cart, *h.ErrorData, []string, int, error) {
	// flag if the action is update
	// removed: bools are always defaulted to false
	// isUpdate is set to true on ValidateStocks when getting cart item children
	// data.IsUpdate = false

	cart, sc, err := GetUserCart(ctx, false)
	if err != nil {
		return nil, nil, nil, sc, err
	}

	user := ctx.Values().Get("user").(u.Payload)
	upid := user.ProjectId

	one := 1
	data.CartId = fmt.Sprint(cart.ID)
	if data.Quantity == nil {
		data.Quantity = &one // default
	}
	bid := cart.BranchId
	data.BranchId = cart.BranchId
	data.Status = "ACTIVE"
	strId := ""
	proceed := true
	ID := data.ID
	if ID != nil {
		strId = fmt.Sprint(data.ID)
		// if update quantity, set temporary productId first
		// to pass the field validation
		// this will be updated with original value on ValidateStocks
		data.ProductId = "temp"
		// set the update flag to true
		data.IsUpdate = true
	} else {
		// if add to cart after scanning barcode
		sku := data.Sku
		if sku != "" && data.ProductId == "" && data.VariantId == "" {
			// get product by sku
			temp, sc, err := p.FindBySku(m.BsonMap{
				"projectId": upid,
				"branchIds": bid,
				"sku":       sku,
			}) // need to use branchIds as filter key to reuse the logic of listing
			if err != nil { // if there is an error
				return nil, h.GetError(err.Error()), nil, sc, err
				// proceed = false // do not proceed but return updated cart
			} else {
				data.ProductId = temp.ID.(string) // there will always be an ID: see FindBySku
				variants := temp.Variants
				if len(variants) > 0 {
					data.VariantId = variants[0].ID.(string) // variants will always have one element: checked on FindBySku
				}
			}
		}
	}

	if proceed {
		// validate errors
		errors := h.Validate(data, "json")
		if len(errors) > 0 {
			return nil, nil, errors, iris.StatusBadRequest, nil
		}

		if strId != "" && *data.Quantity <= 0 {
			// if update quantity and processed quantity is less than or equal to zero,
			// return error
			return nil, h.GetError("CRTITM400"), nil, iris.StatusBadRequest, nil
		}

		// validate product stocks first
		cart.ProjectId = upid // need for product validation
		err = cart.ValidateStocks(&data)
		if err != nil {
			return nil, nil, nil, iris.StatusUnprocessableEntity, err
		}
		cart.ProjectId = "" // empty to not return anymore

		sc, err = data.Save()
		if err != nil || sc != iris.StatusOK {
			return nil, nil, nil, sc, err
		}

		// NOTE:
		// need to sleep for a 25 ms to get the newly added cart item,
		// saving in couchbase is distributed and takes time to be saved totally even if insert already returned success
		// this causes failure to retrieve cart items after save
		time.Sleep(time.Millisecond * time.Duration(25))

		children := data.Children
		if len(children) > 0 {
			ID := data.ID.(string)
			for _, child := range children {
				child.ParentId = ID
				temp, _, _, _, _ := ProceedProcess(ctx, child)
				if temp == nil {
					// if there is error on adding related products, then do just continue adding other addons
					continue
				}
			}
		}
	}

	return &cart, nil, nil, iris.StatusOK, nil
}

func process(ctx iris.Context, data mod.CartItem) {
	temp, ed, errs, sc, err := ProceedProcess(ctx, data)
	if temp == nil {
		if ed == nil {
			ded := ctr.GetDefaultErrorData(err)
			ed = &ded
		}
		ctr.ReturnError(ctx, sc, err, ed, errs)
		return
	}
	cart := *temp

	sc, err = cart.GetItems(true)
	if err != nil {
		ctr.ErrorResponse(ctx, sc, err)
		return
	}

	// set summary
	cart.ComputeSummary()

	// apply discount
	cart, err = ApplyDiscountToCart(ctx, &cart)
	if err != nil {
		cart.DiscountResult = &c.DiscountResult{
			DiscountMessage: err.Error(),
		}
	}

	ctr.SuccessResponse(ctx, cart) // return updated cart
}

// @Summary Add Cart Item
// @Description add product item to cart
// @Tags		cart
// @Accept		json
// @Produce		json
// @Param SampleRequest body cv.AddCartItemRequest true "Create Cart Item"
// @Success 200 {object}	cv.CartItemView			"success"
// @Failure 500 {object}  	common.ErrorResponse 	"error"
// @Router /my_cart/items [post]
func Add(ctx iris.Context) {
	data := mod.CartItem{}
	err := ctx.ReadJSON(&data)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

	process(ctx, data)
}

// @Summary Update Quantity
// @Description update quantity of a cart item
// @Tags		cart
// @Accept		json
// @Produce		json
// @Param ID			path	string	true	"Cart Item ID"
// @Param SampleRequest body cv.AddCartItemRequest true "Cart Item variables to be updated. Undefined variables means that they will not be updated."
// @Success 200 {object}	cv.CartItemView			"success"
// @Failure 500 {object}  	common.ErrorResponse 	"error"
// @Router /my_cart/items/{ID} [put]
func Update(ctx iris.Context) {
	itemId := ctx.Params().Get("ID")
	data := mod.CartItem{}
	err := ctx.ReadJSON(&data)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

	data.ID = itemId

	process(ctx, data)
}

// @Summary Delete Cart Item
// @Description delete cart item
// @Tags		cart
// @Accept		json
// @Produce		json
// @Param ID			path	string	true	"Cart Item ID"
// @Success 200	{object} 	common.SuccessResponse	"success"
// @Failure 400 {object}  	common.ErrorResponse 	"error"
// @Failure 403 {object}  	common.ErrorResponse 	"forbidden error"
// @Router /my_cart/items/{ID} [delete]
func Delete(ctx iris.Context) {
	cart, sc, err := GetUserCart(ctx, true)
	if err != nil {
		ctr.ErrorResponse(ctx, sc, err)
		return
	}

	ID := ctx.Params().Get("ID")
	exist := false
	// check if existing
	cis := cart.Items
	for _, item := range cis {
		if ID == fmt.Sprint(item.ID) {
			exist = true
			break
		}
	}

	if !exist {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, errors.New("cart item does not exist on cart"))
		return
	}

	// check for supervisor password
	pv := PasswordValid(ctx, cart)
	if !pv {
		return
	}

	// append children ids
	toDelete := []string{ID}
	for _, item := range cis {
		if item.ParentId == ID {
			toDelete = append(toDelete, item.ID.(string))
		}
	}

	sc, err = mod.DeleteMany(toDelete)
	if err != nil {
		ctr.ErrorResponse(ctx, sc, err)
		return
	}

	sc, err = cart.GetItems(true)
	if err != nil {
		ctr.ErrorResponse(ctx, sc, err)
		return
	}
	// set summary
	cart.ComputeSummary()

	// apply discount
	cart, err = ApplyDiscountToCart(ctx, &cart)
	if err != nil {
		cart.DiscountResult = &c.DiscountResult{
			DiscountMessage: err.Error(),
		}
	}

	ctr.SuccessResponse(ctx, cart) // return updated cart
}
