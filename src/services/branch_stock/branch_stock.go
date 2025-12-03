package branch_stock

import (
	"encoding/json"
	"time"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"
	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
)

const module = "branch-stocks"

var InBound, OutBound, Return = 1, 2, 3

type BranchPrice struct {
	ID                  interface{} `json:"_id,omitempty"`
	BranchStockId       string      `json:"branchStockId,omitempty" validate:"required"`
	BasePrice           float64     `json:"basePrice,omitempty"`
	Price               float64     `json:"price,omitempty"`
	Tax                 float64     `json:"tax,omitempty"`
	DiscountComputation float64     `json:"discountComputation,omitempty"`
	DiscountPrice       float64     `json:"discountPrice,omitempty"`
	DiscountEligibility string      `json:"discountEligibility,omitempty"`
	MaxOrder            *int        `json:"maxOrder,omitempty"`
	MinOrder            *int        `json:"minOrder,omitempty"`
	TrackQuantity       *bool       `json:"trackQuantity,omitempty"`
	LowStockLimit       *int        `json:"lowStockLimit,omitempty"`
	Status              string      `json:"status,omitempty"`
	UpdatedBy           string      `json:"updatedBy,omitempty" url:"-"`
	CreatedAt           *time.Time  `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt           *time.Time  `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
}

type ProductDetails struct {
	ID                  string `json:"_id"`
	Name                string `json:"name"`
	Sku                 string `json:"sku"`
	OutOfStockBehaviour string `json:"outOfStockBehaviour"`
}

type BranchStock struct {
	ID             interface{} `json:"_id,omitempty"`
	BranchId       string      `json:"branchId,omitempty" url:"branchId" validate:"required"`
	ProductId      string      `json:"productId,omitempty" url:"productId" validate:"required"`
	VariantId      string      `json:"variantId,omitempty" url:"variantId"`
	Classification string      `json:"classification,omitempty" url:"classification"`
	Name           string      `json:"name,omitempty" url:"name"`
	Sku            string      `json:"sku,omitempty" url:"sku"`
	Type           string      `json:"type,omitempty" url:"type"`
	TotalIn        *int        `json:"totalIn,omitempty" url:"totalIn"`
	TotalOut       *int        `json:"totalOut,omitempty" url:"totalOut"`
	TotalRemaining *int        `json:"totalRemaining,omitempty" url:"totalRemaining"`
	LowStockLimit  *int        `json:"lowStockLimit,omitempty" url:"lowStockLimit"`
	TrackQuantity  *bool       `json:"trackQuantity,omitempty" url:"trackQuantity"`
	Status         string      `json:"status,omitempty" url:"status"  example:"ACTIVE" validate:"required"`
	CreatedAt      *time.Time  `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt      *time.Time  `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`

	// Linked Data
	ProductDetails *ProductDetails `json:"productDetails,omitempty"`
	BranchPrice    *BranchPrice    `json:"branchPrice,omitempty"`
}

type BranchStockMovement struct {
	ID        interface{} `json:"_id,omitempty"`
	BranchId  string      `json:"branchId,omitempty" url:"branchId" validate:"required"`
	ProductId string      `json:"productId,omitempty" url:"productId" validate:"required"`
	VariantId string      `json:"variantId,omitempty" url:"variantId"`
	Movement  *int        `json:"movement,omitempty" url:"movement" validate:"required"`
	Quantity  *int        `json:"quantity,omitempty" url:"quantity" validate:"required"`
	Reference string      `json:"reference,omitempty" url:"reference"` // for reference: userId, email, order ID tracking number...
	CreatedAt *time.Time  `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt *time.Time  `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
}

func (data *BranchStock) Unmarshal(response s.Response) error {
	bytes, err := json.Marshal(response.Data)
	if err != nil {
		return err
	}
	err = json.Unmarshal(bytes, &data)
	if err != nil {
		return err
	}
	return nil
}

func UnmarshalArray(data []BranchStock, response s.Response) error {
	bytes, err := json.Marshal(response.Data)
	if err != nil {
		return err
	}
	err = json.Unmarshal(bytes, &data)
	if err != nil {
		return err
	}
	return nil
}

func UnmarshalResponse(response s.Response) (data BranchStock, err error) {
	bytes, err := json.Marshal(response.Data)
	if err != nil {
		return data, err
	}
	err = json.Unmarshal(bytes, &data)
	if err != nil {
		return data, err
	}
	return data, nil
}

func UnmarshalMany(resp s.Response) (data []BranchStock, err error) {
	bytes, err := json.Marshal(resp.Data)
	if err != nil {
		return data, err
	}
	err = json.Unmarshal(bytes, &data)
	if err != nil {
		return data, err
	}
	return data, nil
}

func FindByIds(ids []string, projection m.BsonMap) (response s.Response, err error) {
	bm := &m.BsonMap{
		"_id":         1,
		"url":         1,
		"featuredUrl": 1,
		"thumbUrl":    1,
	}
	if projection != nil {
		bm = &projection
	}
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/find-by-ids",
		Method: "POST",
		Body: m.MultipleId{
			ID:         ids,
			Projection: bm,
			Meta: &h.SortPagination{
				Limit: len(ids),
			},
		},
	}

	return request.Consume()
}

func Raw(filter, projection m.BsonMap, pagination *h.SortPagination) (response s.Response, err error) {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/raw",
		Method: "POST",
		Body: m.RawData{
			Data:       filter,
			Projection: &projection,
			Meta:       pagination,
		},
	}

	return request.Consume()
}

func FindById(ID string, projection m.BsonMap) (response s.Response, err error) {
	return Raw(m.BsonMap{
		"_id": ID,
	}, projection, nil)
}

func FindManyByFilter(filter, projection m.BsonMap) (map[string]map[string]int, error) {
	data := map[string]map[string]int{}
	response, err := Raw(filter, projection, &h.SortPagination{
		Limit: 999999,
	})
	if err != nil {
		return data, err
	}

	stocks, err := UnmarshalMany(response)
	if err != nil {
		return data, err
	}

	for _, s := range stocks {
		pId := s.ProductId
		if data[pId] == nil {
			data[pId] = map[string]int{}
		}
		// s.VariantId will be "" when product has no variant
		data[pId][s.VariantId] = *s.TotalRemaining
	}

	return data, err
}

func Move(data BranchStockMovement) (response s.Response, err error) {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/move",
		Method: "POST",
		Body:   data,
	}

	return request.Consume()
}
