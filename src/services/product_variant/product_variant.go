package product_variant

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/kataras/iris/v12"
	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"
	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
)

const module = "product-variants"

type VariantDistribution struct {
	BranchId    string   `json:"branchId,omitempty"`
	Price       *float64 `json:"price,omitempty"`
	Allocated   int      `json:"allocated,omitempty"`
	Unallocated int      `json:"unallocated,omitempty"`
}

type ProductVariant struct {
	ID                  interface{}                  `json:"_id,omitempty"`
	ProductId           string                       `json:"productId,omitempty" url:"productId"`
	Sku                 string                       `json:"sku,omitempty" url:"sku" validate:"required"`
	Details             map[string]string            `json:"details,omitempty" url:"-"`
	DetailTranslations  map[string]map[string]string `json:"detailTranslations,omitempty"`
	BasePrice           *float64                     `json:"basePrice,omitempty"`
	Price               *float64                     `json:"price,omitempty"`
	Tax                 *float64                     `json:"tax,omitempty"`
	ImageId             string                       `json:"imageId,omitempty" url:"imageId"`
	Description         string                       `json:"description,omitempty" url:"description"`
	DiscountComputation *float64                     `json:"discountComputation,omitempty"`
	DiscountPrice       *float64                     `json:"discountPrice,omitempty"`
	DiscountEligibility string                       `json:"discountEligibility,omitempty"`
	MaxOrder            *int                         `json:"maxOrder,omitempty"`
	MinOrder            *int                         `json:"minOrder,omitempty"`
	TrackQuantity       *bool                        `json:"trackQuantity,omitempty"`
	LowStockLimit       *int                         `json:"lowStockLimit,omitempty"`
	Status              string                       `json:"status,omitempty" url:"status" validate:"required" example:"ACTIVE"`
	CreatedAt           *time.Time                   `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt           *time.Time                   `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
}

func (s *ProductVariant) UnmarshalResponse(response *s.Response) error {
	bytes, err := json.Marshal(response.Data)
	if err != nil {
		return err
	}
	err = json.Unmarshal(bytes, &s)
	if err != nil {
		return err
	}
	return nil
}

func UnmarshalArray(arr *[]ProductVariant, response *s.Response) error {
	bytes, err := json.Marshal(response.Data)
	if err != nil {
		return err
	}
	err = json.Unmarshal(bytes, arr)
	if err != nil {
		return err
	}
	return nil
}

func UnmarshalResponse(response s.Response) (data ProductVariant, err error) {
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

func (ord *ProductVariant) AttachProductData(ctx iris.Context) error {
	return nil
}

func RawQuery(queryData m.QueryData) (response s.Response, err error) {
	return (s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/raw-query",
		Method: "POST",
		Body:   queryData,
	}).Consume()
}

func Raw(filter, projection m.BsonMap, pagination *h.SortPagination) (response s.Response, err error) {
	filter["status"] = "ACTIVE" // get only active products
	proj := m.BsonMap{
		"sku":                 1,
		"price":               1,
		"basePrice":           1,
		"tax":                 1,
		"discountComputation": 1,
		"discountPrice":       1,
		"maxOrder":            1,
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

func FindByFilter(filter, projection m.BsonMap) (data ProductVariant, err error) {
	response, err := Raw(filter, projection, nil)
	if err != nil {
		return data, err
	}

	return UnmarshalResponse(response)
}

func FindByIds(ids []string) (products []ProductVariant, err error) {
	res, err := Raw(m.BsonMap{"_id": m.BsonMap{"$in": ids}}, nil, &h.SortPagination{Page: 1, Limit: len(ids)})

	if err != nil {
		return
	}

	if res.StatusCode != iris.StatusOK {
		err = errors.New(res.Message)
		return
	}
	err = UnmarshalArray(&products, &res)

	return
}

func FindById(ID string, projection m.BsonMap) (data ProductVariant, err error) {
	return FindByFilter(m.BsonMap{"_id": ID}, projection)
}
