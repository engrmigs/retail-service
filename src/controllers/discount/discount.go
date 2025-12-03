package discount

import (
	"errors"

	"github.com/kataras/iris/v12"
	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	c "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers"
	d "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/discount"
)

func Filter(ctx iris.Context) {
	// force discount code case
	filter := d.Discount{}
	// Get Request Query
	err := ctx.ReadQuery(&filter)
	if err != nil {
		c.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}
	filterMap := h.StructToMap(filter, "json", false)
	filterMap["discountCode"] = m.BsonMap{"$regex": "^" + filter.DiscountCode + "$", "$options": "si"}
	discount, err := d.FindRaw(ctx, m.RawData{
		Data: filterMap,
		Meta: &h.SortPagination{Limit: 1},
	})
	if err != nil {
		c.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}
	if len(discount) == 0 {
		c.ErrorResponse(ctx, iris.StatusBadRequest, errors.New("not found"))
		return
	}
	c.SuccessResponse(ctx, discount[0])
}
