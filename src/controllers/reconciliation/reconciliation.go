package reconciliation

import (
	"github.com/kataras/iris/v12"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"

	c "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers"
	mod "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/reconciliation"
	u "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/user"
	_ "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/views/base"
	_ "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/views/common"
)

// @Summary Get List of Reconciliations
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
	temp := mod.Reconciliation{}
	err := ctx.ReadQuery(&temp)
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}
	// set projectId and branchId
	ct := mod.Set(user)
	temp.ProjectId = ct.ProjectId
	temp.BranchId = ct.BranchId

	sp := h.SortPagination{}
	err = ctx.ReadQuery(&sp)
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}

	search := ctx.Request().URL.Query().Get("search")
	filter := mod.SetSearchPayload(search, temp)

	data, sc, err := mod.List(filter, m.BsonMap{
		"_id":             1,
		"referenceNumber": 1,
		"status":          1,
		"requestedBy":     1,
		"details":         1,
		"createdAt":       1,
	}, &sp)
	if err != nil {
		c.ErrorResponse(ctx, sc, err)
		return
	}

	// transform to needed response format
	for i := range data {
		details := data[i].Details
		data[i].Stan = details.Stan
		data[i].TerminalId = details.TerminalId
		data[i].Details = nil // empty
	}

	c.SuccessResponseWithMeta(ctx, data, sp)
}

// @Summary Add Reconciliation
// @Description add Reconciliation
// @Tags		cart
// @Accept		json
// @Produce		json
// @Param SampleRequest body cv.AddReconciliationRequest true "Create Reconciliation"
// @Success 200 {object}	cv.ReconciliationView			"success"
// @Failure 500 {object}  	common.ErrorResponse 	"error"
// @Router /my_cart/items [post]
func Add(ctx iris.Context) {
	user := ctx.Values().Get("user").(u.Payload)
	bid := mod.Set(user).BranchId                // need to get current branchId first
	user, _ = u.GetUserById(ctx, user.ID, false) // get user first and last name
	data := mod.Set(user)
	// then reset
	data.BranchId = bid
	err := ctx.ReadJSON(&data)
	if err != nil {
		c.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

	err = data.Insert()
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}

	c.SuccessResponse(ctx, nil)
}
