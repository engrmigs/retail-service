package related_product

import (
	"encoding/json"
	"time"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"
	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
)

const module = "related-products"

type CustomPrice struct {
	BasePrice           float64 `json:"basePrice,omitempty"`
	Price               float64 `json:"price,omitempty"`
	Tax                 float64 `json:"tax,omitempty"`
	DiscountComputation float64 `json:"discountComputation,omitempty"`
	DiscountPrice       float64 `json:"discountPrice,omitempty"`
	DiscountEligibility string  `json:"discountEligibility,omitempty"`
	MaxOrder            *int    `json:"maxOrder,omitempty"`
	MinOrder            *int    `json:"minOrder,omitempty"`
}

type RelatedProduct struct {
	ID          interface{}  `json:"_id,omitempty"`
	ProjectId   string       `json:"projectId,omitempty" validate:"required"`
	ReferenceId string       `json:"referenceId,omitempty" validate:"required"`
	ProductId   string       `json:"productId,omitempty" validate:"required"`
	VariantIds  []string     `json:"variantIds,omitempty"`
	CustomPrice *CustomPrice `json:"customPrice,omitempty"`
	Status      string       `json:"status,omitempty" url:"status" validate:"required" example:"ACTIVE"`
	CreatedAt   *time.Time   `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt   *time.Time   `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`

	// Linked Data
	// Product      *p.Product          `json:"product,omitempty"`
	// Variants     []pv.ProductVariant `json:"variants,omitempty"`
	// BranchPrices []bp.BranchPrice    `json:"branchPrices,omitempty"`
}

func UnmarshalMany(response s.Response) (data []RelatedProduct, err error) {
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

func UnmarshalResponse(resp s.Response) (data RelatedProduct, err error) {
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

func Raw(filter, projection m.BsonMap, pagination *h.SortPagination) (s.Response, error) {
	proj := m.BsonMap{
		"_id":                 1,
		"referenceId":         1,
		"RelatedProductValue": 1,
	}
	if len(projection) > 0 {
		proj = projection
	}
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/raw",
		Method: "POST",
		Body: m.RawData{
			Data:       filter,
			Projection: &proj,
			Meta:       pagination,
		},
	}

	return request.Consume()
}

func FindOne(filter, projection m.BsonMap) (data RelatedProduct, statusCode int, err error) {
	response, err := Raw(filter, projection, nil)
	if err != nil {
		return data, statusCode, err
	}

	statusCode = response.StatusCode
	if statusCode == 200 {
		data, err = UnmarshalResponse(response)
	}

	return data, statusCode, err
}

func FindMany(filter, projection m.BsonMap, pagination *h.SortPagination) (data []RelatedProduct, statusCode int, err error) {
	response, err := Raw(filter, projection, pagination)
	if err != nil {
		return data, statusCode, err
	}

	statusCode = response.StatusCode
	if statusCode == 200 {
		data, err = UnmarshalMany(response)
	}

	meta := response.Meta
	if meta != nil {
		*pagination = *meta
	}

	return data, statusCode, err
}
