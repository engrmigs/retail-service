package base

import (
	"github.com/kataras/iris/v12"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"

	ctr "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers"
	b "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/base"
	_ "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/views/base"
	_ "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/views/common"
)

const Model = b.Collection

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
	data := b.Base{}

	// Get Request body
	err := ctx.ReadQuery(&data)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}
	sp := h.SortPagination{}
	err = ctx.ReadQuery(&sp)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

	items, err := b.FindMany(ctx.Request().Context(), data, &sp)

	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusUnprocessableEntity, err)
		return
	}

	ctr.SuccessResponse(ctx, m.Model{Data: items, Pagination: &sp})
}

// @Summary Get Item by ID
// @Description get single item type denoted by id
// @Tags		base
// @Accept		json
// @Produce		json
// @Param   ID	path		string     true        		"Item ID"
// @Success 200 {object}	base.BaseView			"success"
// @Failure 400 {object}	common.ErrorResponse 	"error"
// @Failure 403 {object}  	common.ErrorResponse 	"forbidden error"
// @Failure 404 {object}	common.ErrorResponse 	"not found error"
// @Failure 422 {object}  	common.ErrorResponse 	"unprocessable entity error"
// @Router /base/{ID} [get]
func Show(ctx iris.Context) {
	ID := ctx.Params().Get("ID")
	data, err := b.FindById(ctx.Request().Context(), ID)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusUnprocessableEntity, err)
		return
	}
	ctr.SuccessResponse(ctx, data)
}

// @Summary Get Item based on JSON Filter
// @Description get list of item based on filter
// @Tags		base
// @Accept		json
// @Produce		json
// @Param SampleFilter body base.FilterBaseRequest false "Filter item"
// @Success 200	{object} 	base.BaseView		"success"
// @Failure 400 {object}  	common.ErrorResponse 	"error"
// @Failure 404 {object}	common.ErrorResponse 	"not found error"
// @Failure 422 {object}  	common.ErrorResponse 	"unprocessable entity error"
// @Router /base/filter [get]
func Filter(ctx iris.Context) {
	data := b.Base{}

	// Get Request body
	err := ctx.ReadQuery(&data)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}
	pt, err := b.FindOneByFilter(ctx.Request().Context(), data)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusUnprocessableEntity, err)
		return
	}
	ctr.SuccessResponse(ctx, pt)

}

// @Summary Get Item based on Raw Mongodb
// @Description get list of items based on raw mongodb filter
// @Tags		base
// @Accept		json
// @Produce		json
// @Param SampleRequest body common.RawDataRequest true "Raw Query Request. Data is Raw Mongo Query. Meta is pagination. Projection is data returned. Meta and Projection is optional."
// @Success 200	{object} 	base.BaseListView		"success"
// @Failure 400 {object}  	common.ErrorResponse 	"error"
// @Failure 404 {object}	common.ErrorResponse 	"not found error"
// @Failure 403 {object}  	common.ErrorResponse 	"forbidden error"
// @Failure 422 {object}  	common.ErrorResponse 	"unprocessable entity error"
// @Router /base/raw [post]
func Raw(ctx iris.Context) {
	// Get Request body
	data := m.RawData{}
	err := ctx.ReadJSON(&data)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}
	mdl := m.Model{
		Collection: b.Collection,
		Data:       data.Data,
		Context:    ctx.Request().Context(),
		Pagination: data.Meta,
		Projection: data.Projection,
	}
	err = mdl.Raw()
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusUnprocessableEntity, err)
		return
	}
	ctr.SuccessResponse(ctx, mdl)
}

// @Summary Get Items based on ID List
// @Description get list of product types based on raw mongodb filter
// @Tags		base
// @Accept		json
// @Produce		json
// @Param SampleRequest body common.MultipleIdRequest true "Multiple Id Request. ID field is array of Ids to be searched. Meta is pagination. Meta and Projection is optional."
// @Success 200 {object} base.BaseListView	"success"
// @Failure 400 {object}  common.ErrorResponse "error"
// @Failure 403 {object}  	common.ErrorResponse 	"forbidden error"
// @Failure 422 {object}  	common.ErrorResponse 	"unprocessable entity error"
// @Router /base/find-by-ids [post]
func FindByIds(ctx iris.Context) {
	mi := m.MultipleId{}
	err := ctx.ReadJSON(&mi)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

	bs, err := b.FindByIds(ctx, mi)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusUnprocessableEntity, err)
		return
	}

	ctr.SuccessResponse(ctx, bs)
}

// @Summary Create Single Items
// @Description create a single item and get saved details
// @Tags		base
// @Accept		json
// @Produce		json
// @Param SampleRequest body base.SingleBaseRequest true "Create Item"
// @Success 200	{object} 	base.BaseView		"success"
// @Failure 400 {object}  	common.ErrorResponse 	"error"
// @Failure 403 {object}  	common.ErrorResponse 	"forbidden error"
// @Failure 422 {object}  	common.ErrorResponse 	"unprocessable entity error"
// @Router /base [post]
func Insert(ctx iris.Context) {
	data := b.Base{}
	err := ctx.ReadJSON(&data)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

	// validate errors
	errors := h.Validate(data, "json")
	if len(errors) > 0 {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, nil, errors)
		return
	}

	err = data.Insert(ctx.Request().Context())
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusUnprocessableEntity, err)
		return
	}

	ctr.SuccessResponse(ctx, data)
}

// @Summary Create Multiple Items
// @Description create multiple items and get saved details
// @Tags		base
// @Accept		json
// @Produce		json
// @Param SampleRequest body []base.SingleBaseRequest true "Definition Array"
// @Success 200	{object} 	common.MultipleCreateIdResponse		"success"
// @Failure 400 {object}  	common.ErrorResponse 				"error"
// @Failure 403 {object}  	common.ErrorResponse 	"forbidden error"
// @Failure 422 {object}  	common.ErrorResponse 	"unprocessable entity error"
// @Router /base/bulk [post]
func InsertMany(ctx iris.Context) {
	raw := false
	if ctx.GetHeader("raw") == "true" {
		raw = true
	}
	// Get Request body
	dataArr := []b.Base{}
	err := ctx.ReadJSON(&dataArr)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

	for _, data := range dataArr {
		if !raw {
			// validate errors
			errors := h.Validate(data, "json")
			if len(errors) > 0 {
				ctr.ErrorResponse(ctx, iris.StatusBadRequest, nil, errors)
				return
			}
		}
	}

	bs, err := b.InsertMany(ctx, dataArr)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusUnprocessableEntity, nil)
		return
	}

	ctr.SuccessResponse(ctx, bs)
}

// @Summary Update Single Item by ID
// @Description update a single item based on id, accepts partial parameter update
// @Tags		base
// @Accept		json
// @Produce		json
// @Param ID			path	string	true	"Item ID"
// @Param SampleRequest body base.SingleBaseRequest true "Item variables to be update. Undefined variables means that they will not be updated."
// @Success 200	{object} 	base.BaseView		"success"
// @Failure 400 {object}  	common.ErrorResponse 	"error"
// @Failure 403 {object}  	common.ErrorResponse 	"forbidden error"
// @Failure 422 {object}  	common.ErrorResponse 	"unprocessable entity error"
// @Router /base/{ID} [put]
func Update(ctx iris.Context) {
	ID := ctx.Params().Get("ID")
	data := b.Base{}
	err := ctx.ReadJSON(&data)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

	updatedt, err := b.Update(ctx.Request().Context(), ID, data)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusUnprocessableEntity, err)
		return
	}

	ctr.SuccessResponse(ctx, updatedt)
}

// @Summary Update Multiple Item
// @Description update multiple items and get saved details
// @Tags		base
// @Accept		json
// @Produce		json
// @Param product. body common.UpdateManyRequest true "Data defines what variables are to be updated. Filter defines which documents will be updated"
// @Success 200	{object} 	common.UpdateManyResponse	"success"
// @Failure 400 {object}  	common.ErrorResponse 		"error"
// @Failure 403 {object}  	common.ErrorResponse 	"forbidden error"
// @Failure 422 {object}  	common.ErrorResponse 	"unprocessable entity error"
// @Router /base/bulk [put]
func UpdateMany(ctx iris.Context) {
	umd := m.UpdateOneManyData{}
	err := ctx.ReadJSON(&umd)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}
	mdl := m.Model{
		Collection: b.Collection,
		Data:       umd,
		Context:    ctx.Request().Context(),
	}
	mc, err := mdl.UpdateMany()
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusUnprocessableEntity, err)
		return
	}

	ctr.SuccessResponse(ctx, iris.Map{"modifiedCount": mc})
}

// @Summary Delete Single Item by ID
// @Description delete a single item based on id
// @Tags		base
// @Accept		json
// @Produce		json
// @Param   ID	path		string     true        		"Item ID"
// @Success 200	{object} 	common.SuccessResponse		"success"
// @Failure 400 {object}  	common.ErrorResponse 	"error"
// @Failure 403 {object}  	common.ErrorResponse 	"forbidden error"
// @Failure 422 {object}  	common.ErrorResponse 	"unprocessable entity error"
// @Router /base/{ID} [delete]
func Delete(ctx iris.Context) {
	err := b.DeleteById(
		ctx.Request().Context(),
		ctx.Params().Get("ID"))
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusUnprocessableEntity, err)
		return
	}

	ctr.SuccessResponse(ctx, nil)
}

// @Summary Delete Multiple Items
// @Description delete multiple items using multiple ids
// @Tags		base
// @Accept		json
// @Produce		json
// @Param SampleRequest body common.MultipleIdRequest true "Multiple Id Request. ID field is array of Ids to be deleted. Meta is pagination. Meta and Projection is optional."
// @Success 200	{object} 	common.SuccessResponse	"success"
// @Failure 400 {object}  	common.ErrorResponse 	"error"
// @Failure 403 {object}  	common.ErrorResponse 	"forbidden error"
// @Failure 422 {object}  	common.ErrorResponse 	"unprocessable entity error"
// @Router /base/bulk [delete]
func DeleteMany(ctx iris.Context) {
	mi := m.MultipleId{}
	err := ctx.ReadJSON(&mi)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

	err = b.DeleteManyById(ctx, mi.ID)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusUnprocessableEntity, err)
		return
	}

	ctr.SuccessResponse(ctx, nil)
}
