package product

import (
	"github.com/kataras/iris/v12"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"

	ctr "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers"
	mod "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/product"
	rp "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/related_product"
	u "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/user"
	_ "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/views/base"
	_ "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/views/common"
)

// @Summary Get List of Items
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

	filter := mod.Product{}
	// Get Request Query
	err := ctx.ReadQuery(&filter)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

	// set projectId from token
	filter.ProjectId = user.ProjectId
	branches := user.GetBranchesStringArray()
	if len(branches) > 0 {
		filter.BranchIds = append(filter.BranchIds, branches[0])
	}

	sp := h.SortPagination{}
	err = ctx.ReadQuery(&sp)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

	data, sc, err := mod.ListV2(filter, &sp)
	if err != nil {
		ctr.ErrorResponse(ctx, sc, err)
		return
	}

	ctr.SuccessResponse(ctx, m.Model{Data: data, Pagination: &sp})
}

// @Summary Get Variants of a product
// @Description get variants and attributes of a product
// @Tags		base
// @Accept		json
// @Produce		json
// @Param SampleFilter query base.FilterBaseRequest false "Filter item"
// @Success 200	{object} 	base.BaseListView		"success"
// @Failure 400 {object}  	common.ErrorResponse 	"error"
// @Failure 403 {object}  	common.ErrorResponse 	"forbidden error"
// @Failure 422 {object}  	common.ErrorResponse 	"unprocessable entity error"
// @Router /products/{ID}/varaints [get]
func GetVariants(ctx iris.Context) {
	user := ctx.Values().Get("user").(u.Payload)
	ID := ctx.Params().Get("ID")
	bid := ""
	branches := user.GetBranchesStringArray()
	if len(branches) > 0 {
		bid = branches[0] // user will laways have branch
	}

	data, sc, err := mod.GetVariants(ID, bid)
	if err != nil {
		ctr.ErrorResponse(ctx, sc, err)
		return
	}

	ctr.SuccessResponse(ctx, data)
}

// @Summary Get related products of a product
// @Description get related products of a product
// @Tags		base
// @Accept		json
// @Produce		json
// @Param SampleFilter query base.FilterBaseRequest false "Filter item"
// @Success 200	{object} 	base.BaseListView		"success"
// @Failure 400 {object}  	common.ErrorResponse 	"error"
// @Failure 403 {object}  	common.ErrorResponse 	"forbidden error"
// @Failure 422 {object}  	common.ErrorResponse 	"unprocessable entity error"
// @Router /products/{ID}/related-products [get]
func GetRelatedProducts(ctx iris.Context) {
	user := ctx.Values().Get("user").(u.Payload)
	ID := ctx.Params().Get("ID")

	// filter := mod.Product{}
	// // Get Request Query
	// err := ctx.ReadQuery(&filter)
	// if err != nil {
	// 	ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
	// 	return
	// }

	// set projectId from token
	pid := user.ProjectId
	branches := user.GetBranchesStringArray()
	bid := ""
	if len(branches) > 0 {
		bid = branches[0]
	}

	sp := h.SortPagination{}
	err := ctx.ReadQuery(&sp)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

	relatedProducts, sc, err := rp.FindMany(
		m.BsonMap{
			"referenceId": ID,
			"projectId":   pid,
		},
		m.BsonMap{
			"productId":   1,
			"variantIds":  1,
			"customPrice": 1,
			"status":      1,
		},
		&h.SortPagination{Limit: 9999},
	)
	if err != nil {
		ctr.ErrorResponse(ctx, sc, err)
		return
	}

	relatedProductIds := []string{}
	priceModMap := map[string]*rp.CustomPrice{}
	for _, rp := range relatedProducts {
		relatedProductIds = append(relatedProductIds, rp.ProductId)
		cp := rp.CustomPrice
		if cp != nil {
			priceModMap[rp.ID.(string)] = cp
		}
	}

	productMap, err := mod.FindProductsWithCompleteData(bid, relatedProductIds, nil)
	if err != nil {
		ctr.ErrorResponse(ctx, sc, err)
		return
	}

	data := []mod.Product{}
	for _, v := range relatedProducts {
		product := productMap[v.ProductId]
		if product.ID != nil && v.Status == "ACTIVE" {
			temp := product

			rpid := v.ID.(string)
			temp.RelatedProductId = rpid

			// update price based on custom price
			bp, tax, p, dc := temp.BasePrice, temp.Tax, temp.Price, temp.DiscountComputation
			if cp, ok := priceModMap[rpid]; ok {
				bp = cp.BasePrice
				tax = cp.Tax
				p = cp.Price
				dc = cp.DiscountComputation
			}
			temp.BasePrice = bp
			temp.Tax = tax
			temp.Price = p
			temp.DiscountComputation = dc

			proceed := true
			ts := temp.Stocks
			tq := temp.TrackQuantity
			totalStocks := 0
			if ts != nil {
				totalStocks = *ts
			}
			if h.IsTrue(product.HasVariants) {
				vids := v.VariantIds
				variants := []mod.ProductVariant{}
				if len(vids) > 0 { // if there are selected variants only
					for _, v2 := range vids {
						variant := product.VariantsMap[v2]
						if variant != nil && variant.Status == "ACTIVE" {
							vtq := h.IsTrue(variant.TrackQuantity)
							vs := variant.Stocks
							stocks := 0
							if vs != nil {
								stocks = *vs
							}
							if !vtq || (vtq && stocks > 0) {
								temp2 := *variant
								temp2.Image = nil // empty

								// update price based on custom price
								temp2.BasePrice = bp
								temp2.Tax = tax
								temp2.Price = p
								temp2.DiscountComputation = dc

								variants = append(variants, temp2)
							}
						}
					}
				} else { // if none, show all
					for _, v2 := range product.VariantsMap {
						temp2 := *v2
						vtq := h.IsTrue(temp2.TrackQuantity)
						vs := temp2.Stocks
						stocks := 0
						if vs != nil {
							stocks = *vs
						}
						if temp2.Status == "ACTIVE" && (!vtq || (vtq && stocks > 0)) {
							temp2.Image = nil // empty

							// update price based on custom price
							temp2.BasePrice = bp
							temp2.Tax = tax
							temp2.Price = p
							temp2.DiscountComputation = dc

							variants = append(variants, temp2)
						}
					}
				}

				if len(variants) == 0 {
					proceed = false // meaning no variants is available and have stocks
				} else {
					temp.Variants = variants
				}
			} else if temp.Status != "ACTIVE" { // meaning the product without variants is not active
				proceed = false
			} else if h.IsTrue(tq) && totalStocks <= 0 { // meaning if track quantity is true and stocks is zero
				proceed = false
			}

			// if product has variants and no variants is availble or have no stocks,
			// do not return the product
			// or if no variants and no stocks or inactive, do not return
			if proceed {
				// empty the following
				temp.Images = nil
				temp.RelatedProducts = nil
				temp.HasRelatedProducts = nil

				data = append(data, temp)
			}
		}
	}

	ctr.SuccessResponse(ctx, iris.Map{"relatedProducts": data})
}
