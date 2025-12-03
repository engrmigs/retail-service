package home

import (
	"strings"

	"github.com/kataras/iris/v12"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"

	ctr "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers"
	crt "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/cart"
	cat "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/category"
	p "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/product"
	u "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/user"
	_ "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/views/base"
	_ "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/views/common"
)

// @Summary Get Products, Categories and Cart
// @Description Get Products, Categories and Cart
// @Tags		base
// @Accept		json
// @Produce		json
// @Param   page	query	int	false	"Page for pagination"
// @Param   limit	query	int	false	"Page Size"
// @Param   branchId	query	string	id	"Page Size"
// @Param SampleFilter query base.FilterBaseRequest false "Filter item"
// @Success 200	{object} 	base.BaseListView		"success"
// @Failure 400 {object}  	common.ErrorResponse 	"error"
// @Failure 403 {object}  	common.ErrorResponse 	"forbidden error"
// @Failure 422 {object}  	common.ErrorResponse 	"unprocessable entity error"
// @Router /base [get]
func Get(ctx iris.Context) {
	user := ctx.Values().Get("user").(u.Payload)
	userId := user.ID
	projectId := user.ProjectId

	errArr := []string{}
	data := m.BsonMap{}
	categories, _, err := cat.List(projectId)
	if err != nil {
		errArr = append(errArr, "categories: "+err.Error())
	}
	data["categories"] = categories
	sp := h.SortPagination{}
	err = ctx.ReadQuery(&sp)
	if err != nil {
		errArr = append(errArr, "products: "+err.Error())
	}
	bIds := user.GetBranchesStringArray()
	products, _, err := p.List(p.Product{ProjectId: projectId, BranchIds: bIds}, &sp)
	if err != nil {
		errArr = append(errArr, "products: "+err.Error())
	}
	data["products"] = m.BsonMap{
		"data": products,
		"meta": sp,
	}
	cart := crt.Cart{
		UserId: userId,
	}
	_, err = cart.Get()
	if err != nil {
		errArr = append(errArr, "carts: "+err.Error())
	}
	_, err = cart.GetItems(true)
	if err != nil {
		errArr = append(errArr, "carts: "+err.Error())
	}
	data["cart"] = cart

	msg := ""
	if len(errArr) > 0 { // return as message
		msg = strings.Join(errArr, "; ")
	}

	ctr.SuccessResponse(ctx, data, msg)
}
