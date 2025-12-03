package cart

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"time"

	"github.com/kataras/iris/v12"
	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	mod "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/cart"
	d "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/discount"
	dfi "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/discount/free_item"
	u "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/user"
)

const PERCENTAGE_MULTIPLIER = 100.00

func ApplyDiscountToCart(ctx iris.Context, cart *mod.Cart) (result mod.Cart, err error) {
	if len(cart.MenuItems) == 0 {
		return *cart, nil
	}
	discountCode := ctx.Request().URL.Query().Get("discountCode")
	discountId := ctx.Request().URL.Query().Get("discountId")
	if discountCode != "" {
		result, err = ApplyDiscountToCartByCode(ctx, cart, discountCode)
	} else if discountId != "" {
		result, err = ApplyDiscountToCartById(ctx, cart, discountId)
	} else {
		result, err = ApplyAutomaticDiscount(ctx, cart)
	}
	if err != nil {
		return
	}
	return result, nil
}

func ApplyDiscountToCartById(ctx iris.Context, cart *mod.Cart, discountId string) (result mod.Cart, err error) {
	user := ctx.Values().Get("user").(u.Payload)
	discounts, err := d.FindRaw(ctx, m.RawData{
		Data: m.BsonMap{
			"_id":       discountId,
			"projectId": user.ProjectId,
		},
		Meta: &h.SortPagination{
			Limit: 1,
		},
	})
	if err != nil {
		return *cart, err
	}
	if len(discounts) == 0 {
		err = errors.New("discount not found")
		return *cart, err
	}
	return ComputeDiscountFromCart(ctx, *cart, discounts[0])
}

func ApplyDiscountToCartByCode(ctx iris.Context, cart *mod.Cart, discountCode string) (result mod.Cart, err error) {
	user := ctx.Values().Get("user").(u.Payload)
	filterMap := h.StructToMap(d.Discount{
		ProjectId:    user.ProjectId,
		DiscountCode: discountCode,
	}, "json", false)
	filterMap["discountCode"] = m.BsonMap{"$regex": "^" + discountCode + "$", "$options": "si"}
	discount, err := d.FindRaw(ctx, m.RawData{
		Data: filterMap,
		Meta: &h.SortPagination{Limit: 1},
	})
	if err != nil {
		return *cart, err
	}
	if len(discount) == 0 {
		err = errors.New("not found")
		return *cart, err
	}
	return ComputeDiscountFromCart(ctx, *cart, discount[0])
}

func ApplyAutomaticDiscount(ctx iris.Context, cart *mod.Cart) (result mod.Cart, err error) {
	user := ctx.Values().Get("user").(u.Payload)
	isAuto := true
	discount, err := d.FindOneByFilter(ctx, d.Discount{
		ProjectId:   user.ProjectId,
		IsAutomatic: &isAuto,
		Status:      "ACTIVE",
	})
	if err != nil {
		return *cart, err
	}
	if reflect.ValueOf(discount).IsZero() {
		err = errors.New("not found")
		return *cart, err
	}
	return ComputeDiscountFromCart(ctx, *cart, discount)
}

func CreateMenuInfoMaps(cart *mod.Cart) (map[string]int, map[string]float64, map[string]map[string]bool) {
	quantityMap := map[string]int{}
	categoryMap := map[string]map[string]bool{} // categoryId: {menuId: true, menuId2: true}
	priceMap := map[string]float64{}
	for _, ci := range cart.MenuItems {
		menuId := ci.MenuId
		if menuId == "" {
			continue
		}
		quantity := h.Int(ci.Quantity)
		quantityMap[menuId] += quantity

		menu := ci.Menu
		if menu != nil {
			price := menu.BasePrice * float64(quantity)
			tax := price * (menu.Tax / PERCENTAGE_MULTIPLIER)
			priceMap[menuId] += h.GetMonetaryValue(price + tax)
			for _, a := range menu.CategoryIds {
				if categoryMap[a] == nil {
					categoryMap[a] = map[string]bool{}
				}
				categoryMap[a][menuId] = true
			}
		}

	}
	return quantityMap, priceMap, categoryMap
}

func ComputeTotalDiscountFromCart(discountType string, cart *mod.Cart, discountValue float64, useAmount *float64) {
	percentageAmount := cart.Summary.TotalAmount
	if useAmount != nil {
		percentageAmount = *useAmount
	}

	switch discountType {
	case "Percentage":
		discountValue = percentageAmount * discountValue / PERCENTAGE_MULTIPLIER
		fallthrough
	case "Fixed Amount":
		cart.Summary.Discount += h.GetMonetaryValue(discountValue)
		cart.Summary.TotalAmount = h.GetMonetaryValue(cart.Summary.TotalAmount - cart.Summary.Discount)
	}
}

func EvaluateMinimumRequirements(discount *d.Discount, totalAmount float64, totalQuantity int) bool {
	switch discount.MinRequirement {
	case "amount":
		minAmount := 0.00
		if discount.MinAmount != nil {
			minAmount = *discount.MinAmount
		}
		if totalAmount >= minAmount {
			return true
		}
	case "item quantity", "order quantity":
		minQuantity := 0
		if discount.MinQuantity != nil {
			minQuantity = *discount.MinQuantity
		}
		if totalQuantity >= minQuantity {
			return true
		}
	case "none":
		if totalAmount > 0 {
			return true
		}
	}
	return false
}

func ComputeDiscountFromCart(ctx iris.Context, cart mod.Cart, discount d.Discount) (result mod.Cart, err error) {
	result = cart
	discountResult := mod.DiscountResult{}
	result.DiscountResult = &discountResult
	now := time.Now()

	if discount.Status != "ACTIVE" {
		err = errors.New("discount is not active")
		return
	}

	if discount.ActiveDate != nil {
		if discount.ActiveDate.Start != nil {
			if discount.ActiveDate.Start.After(now) {
				err = errors.New("discount period has not yet started")
				return
			}
		}
		if discount.ActiveDate.End != nil {
			if !discount.ActiveDate.End.After(now) {
				err = errors.New("discount period has expired")
				return
			}
		}
	}

	if discount.UsageLimit != nil {
		if *discount.UsageLimit != 0 {
			if *discount.Usage >= *discount.UsageLimit {
				err = errors.New("discount usage has been reached")
				return
			}
		}
	}

	proceed := true // flag to proceed processing discount

	// check if discount is applicable to branch
	bid := cart.BranchId
	bids := discount.BranchIds
	if len(bids) > 0 {
		proceed = false
		if slices.Contains(bids, bid) {
			proceed = true
		}
	}

	if proceed {
		// check if paymentMethod is elligible for discount
		paymentId := ctx.Values().Get("paymentId")
		arr := []string{}
		b, _ := json.Marshal(discount.PaymentMethod)
		json.Unmarshal(b, &arr)

		// !!! Just a magical patch, not recommended T.T !!!
		// if all payment methods are selected, currently there are 4
		// proceed and if not check if included
		if len(arr) < 4 {
			if paymentId != "" {
				proceed = false
				for _, a := range arr {
					if a == paymentId {
						proceed = true
						break
					}
				}
			} else {
				proceed = false
			}
		}
	} else {
		err = errors.New("not applicable to branch")
		return
	}

	if proceed {
		discountResult.DiscountCode = discount.DiscountCode
		discountResult.DiscountId = discount.ID.(string)
		switch discount.Type {
		case "Fixed Amount":
			fallthrough
		case "Percentage":
			canApply := false
			switch discount.AppliesTo {
			case "Entire Order":
				cartItemCount := 0
				for i := range cart.MenuItems {
					if cart.MenuItems[i].Quantity != nil {
						cartItemCount = cartItemCount + *cart.MenuItems[i].Quantity
					}
				}
				canApply = EvaluateMinimumRequirements(&discount, cart.Summary.TotalAmount, cartItemCount)
				if !canApply {
					err = errors.New("does not meet minimum requirements")
					return
				}
				ComputeTotalDiscountFromCart(discount.Type, &result, *discount.Value, nil)
			case "Specific Menu Category":
				quantityMap, priceMap, categoryMap := CreateMenuInfoMaps(&cart)

				totalQuantity := 0
				totalAmount := 0.00
				alreadyAdded := map[string]bool{}
				for _, mcid := range discount.MenuCategoryIds {
					arr := categoryMap[mcid]
					for k := range arr {
						if !alreadyAdded[k] {
							totalQuantity += quantityMap[k]
							totalAmount += priceMap[k]
							alreadyAdded[k] = true
						}
					}
				}
				canApply := EvaluateMinimumRequirements(&discount, totalAmount, totalQuantity)
				if !canApply {
					err = errors.New("does not meet minimum requirements")
					return
				}
				ComputeTotalDiscountFromCart(discount.Type, &result, *discount.Value, &totalAmount)
			case "Specific Menus":
				quantityMap, priceMap, _ := CreateMenuInfoMaps(&cart)

				totalQuantity := 0
				totalAmount := 0.00
				for _, mnid := range discount.MenuIds {
					totalQuantity += quantityMap[mnid]
					totalAmount += priceMap[mnid]
				}
				canApply := EvaluateMinimumRequirements(&discount, totalAmount, totalQuantity)
				if !canApply {
					err = errors.New("does not meet minimum requirements")
					return
				}
				ComputeTotalDiscountFromCart(discount.Type, &result, *discount.Value, &totalAmount)
			}
		case "Free Item":
			cartItemCount := 0
			for i := range cart.MenuItems {
				if cart.MenuItems[i].Quantity != nil {
					cartItemCount = cartItemCount + *cart.MenuItems[i].Quantity
				}
			}
			canApply := EvaluateMinimumRequirements(&discount, cart.Summary.TotalAmount, cartItemCount)
			if !canApply {
				err = errors.New("does not meet minimum requirements")
				return
			}

			discountFreeItems, ferr := dfi.FindRaw(ctx, m.RawData{
				Data: m.BsonMap{
					"discountId": discount.ID.(string),
				},
				Meta: &h.SortPagination{Limit: 999},
			})
			if ferr != nil {
				err = ferr
				return
			}
			dfi.AttachLinkedDataArray(ctx, discountFreeItems)
			freeItems := []mod.FreeItemView{}
			bytes, _ := json.Marshal(discountFreeItems)
			json.Unmarshal(bytes, &freeItems)
			discountResult.FreeItems = freeItems
		}
	} else {
		err = errors.New("payment method not supported")
		return
	}

	return
}
