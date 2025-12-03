package branch_price

import (
	"time"
)

type BranchPrice struct {
	ID                  interface{} `json:"_id,omitempty"`
	BranchStockId       string      `json:"branchStockId,omitempty" validate:"required"`
	BasePrice           *float64    `json:"basePrice,omitempty" validate:"required"`
	Tax                 *float64    `json:"tax,omitempty"`
	SalePrice           *float64    `json:"salePrice,omitempty"`
	DiscountComputation *float64    `json:"discountComputation,omitempty"`
	DiscountPrice       *float64    `json:"discountPrice,omitempty"`
	UpdatedBy           string      `json:"updatedBy,omitempty" url:"-"`
	CreatedAt           *time.Time  `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt           *time.Time  `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
}
