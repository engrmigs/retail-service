package checkout

import (
	"github.com/kataras/iris/v12"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"
	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
)

const (
	module = "products"
)

type ComputeProductPayload struct {
	CartId        string  `json:"cartId,omitempty" validate:"required"`
	BranchId      string  `json:"branchId,omitempty" validate:"required"`
	ProjectId     string  `json:"projectId,omitempty" validate:"required"`
	PaymentAmount float64 `json:"paymentAmount,omitempty" validate:"required"`
	DiscountCode  string  `json:"discountCode,omitempty"`
}

type ComputeProductSummary struct {
	BranchId       string          `json:"branchId,omitempty" validate:"required"`
	ProductDetails []ProductDetail `json:"productDetails,omitempty" validate:"required"`
	PaymentAmount  float64         `json:"paymentAmount,omitempty" validate:"required"`
	DiscountAmount float64         `json:"discountAmount,omitempty"`
}

type ProductDetail struct {
	ProductId        string  `json:"productId,omitempty"`
	ProductVariantId string  `json:"productVariantId,omitempty"`
	Quantity         int     `json:"quantity,omitempty"`
	DiscountAmount   float64 `json:"discountAmount,omitempty"`
	IsFreeItem       *bool   `json:"isFreeItem,omitempty"`
}

func (cpsp *ComputeProductSummary) ComputeProductSummaryRequest(ctx iris.Context) s.Request {
	return s.Request{
		Uri:    cfg.Services[module] + "/api/v1/product-computation/product-summary",
		Method: ctx.Request().Method,
		Body:   cpsp,
	}
}

// func (data *Order) UnmarshalResponse(response *s.Response) (err error) {
// 	bytes, err := json.Marshal(response.Data)
// 	if err != nil {
// 		return err
// 	}
// 	err = json.Unmarshal(bytes, &data)
// 	if err != nil {
// 		return err
// 	}
// 	return nil
// }
