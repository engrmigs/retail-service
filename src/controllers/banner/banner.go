package banner

import (
	"github.com/kataras/iris/v12"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"

	c "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers"
	mod "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/banner"
	u "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/user"
	_ "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/views/base"
	_ "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/views/common"
)

// @Summary Get List of Banners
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
// @Router /banners/{platform} [get]
func List(ctx iris.Context) {
	user := ctx.Values().Get("user").(u.Payload)
	branches := user.GetBranchesStringArray()
	// get query filter first for transactionType and status
	temp := mod.Banner{}
	err := ctx.ReadQuery(&temp)
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}

	sp := h.SortPagination{}
	err = ctx.ReadQuery(&sp)
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}

	filter := h.StructToMap(temp, "json", true)
	filter["projectId"] = user.ProjectId
	filter["branchIds"] = m.BsonMap{"$in": []string{branches[0]}} // supossedly user will always have branch in login
	filter["platform"] = m.BsonMap{"$in": []string{ctx.Params().Get("platform")}}

	data, sc, err := mod.List(filter, nil, &sp, ctx.GetHeader("Authorization"))
	if err != nil {
		c.ErrorResponse(ctx, sc, err)
		return
	}

	mod.AttachMedia(data)

	c.SuccessResponseWithMeta(ctx, data, sp)
}
