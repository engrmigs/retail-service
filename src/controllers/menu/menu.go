package menu

import (
	"github.com/kataras/iris/v12"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"

	ctr "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers"
	mod "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/menu"
	cat "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/menu_category"

	u "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/user"
	_ "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/views/base"
	_ "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/views/common"
)

// @Summary Get List of Menu Categories
// @Description get list of menu categories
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
func GetCategories(ctx iris.Context) {
	// set projectId from token
	user := ctx.Values().Get("user").(u.Payload)

	data := []cat.Category{}
	sc := 0
	var err error

	if user.IsKiosk {
		data, sc, err = cat.ListV2(user.ProjectId)
	} else {
		data, sc, err = cat.List(user.ProjectId)
	}

	if err != nil {
		ctr.ErrorResponse(ctx, sc, err)
		return
	}

	ctr.SuccessResponse(ctx, data)
}

// @Summary Get List of Menu
// @Description get list of Menu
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

	filter := mod.Menu{}
	// Get Request Query
	err := ctx.ReadQuery(&filter)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

	// set projectId from token
	filter.ProjectId = user.ProjectId
	branches := user.GetBranchesStringArray()
	bm := h.StructToMap(filter, "json", true)
	if len(branches) > 0 {
		bm["branchIds"] = branches[0]
	}

	sp := h.SortPagination{}
	err = ctx.ReadQuery(&sp)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

	data, sc, err := mod.List(bm, nil, &sp)
	if err != nil {
		ctr.ErrorResponse(ctx, sc, err)
		return
	}

	// set isAvailable flags
	mod.ValidateAvailability(&data)
	// remove menu recipes and raw mats of related recipes
	mod.EmptyRecipes(&data, true)

	ctr.SuccessResponse(ctx, m.Model{Data: data, Pagination: &sp})
}

func Show(ctx iris.Context) {
	ID := ctx.Params().Get("ID")
	bm := m.BsonMap{"_id": ID}

	// need to add branch id to filter for stocks
	user := ctx.Values().Get("user").(u.Payload)
	branches := user.GetBranchesStringArray()
	if len(branches) > 0 {
		bm["branchIds"] = branches[0]
	}

	arr, sc, err := mod.List(bm, nil, nil)
	if err != nil {
		ctr.ErrorResponse(ctx, sc, err)
		return
	}

	// set isAvailable flags
	mod.ValidateAvailability(&arr)
	// remove menu recipes and raw mats of related recipes
	mod.EmptyRecipes(&arr, false)

	data := mod.Menu{}
	if len(arr) > 0 {
		data = arr[0]
		// remove unnecessary
		data.EmptyAvailability()

		// remove the attributes options that are not included as recipe variant
		data.RemoveExcludedAttributes()
	}

	ctr.SuccessResponse(ctx, data)
}
