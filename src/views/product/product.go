package computation

import (
	c "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/views/common"
)

type ProductDetail struct {
	ProductId        string   `json:"productId,omitempty"`
	ProductVariantId string   `json:"variantId,omitempty"`
	Quantity         int      `json:"quantity,omitempty"`
	Discount         *float64 `json:"discount,omitempty"`
	IsFreeItem       *bool    `json:"isFreeItem,omitempty"`
}

type ProductComputationRequest struct {
	BranchId       string          `json:"branchId,omitempty"`
	ProductDetails []ProductDetail `json:"productDetails,omitempty" validate:"required"`
	PaymentAmount  float64         `json:"paymentAmount,omitempty"`
}

type ProductsComputation struct {
	Subtotal float64 `json:"subtotal"`
	Tax      float64 `json:"tax"`
	Discount float64 `json:"discount"`
	Total    float64 `json:"total"`
	Change   float64 `json:"change"`
}

type ProductComputationResponse struct {
	Data    ProductsComputation `json:"data"`
	Message string              `json:"message"`
	Meta    c.SortPagination    `json:"meta"`
}

type SummaryComputationItem struct {
	UnitPrice   float64           `json:"unitPrice,omitempty"`
	Quantity    int               `json:"quantity,omitempty"`
	Price       float64           `json:"price,omitempty"`
	Discount    float64           `json:"discount,omitempty"`
	TotalPrice  float64           `json:"totalPrice,omitempty"`
	ProductName string            `json:"productName,omitempty"`
	Translation map[string]string `json:"translation,omitempty"`
	Sku         string            `json:"sku,omitempty"`
	ProductId   string            `json:"productId,omitempty"`
	VariantId   string            `json:"variantId,omitempty"`
}

type ProductSummaryComputation struct {
	DiscountCode    string                   `json:"discountCode,omitempty"`
	DiscountId      string                   `json:"discountId,omitempty"`
	DiscountMessage string                   `json:"discountMessage,omitempty"`
	FreeItems       []SummaryComputationItem `json:"freeItems,omitempty"`
	Items           []SummaryComputationItem `json:"items"`
	Total           ProductsComputation      `json:"total"`
}

type ProductSummaryResponse struct {
	Data    ProductSummaryComputation `json:"data"`
	Message string                    `json:"message"`
	Meta    c.SortPagination          `json:"meta"`
}
