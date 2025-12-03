package cart_item

import (
	"encoding/json"
	"fmt"
	"time"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"

	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
	p "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/product"
)

const (
	module = "cart-items"
)

type BulkCartItemUpdate struct {
	UserId interface{} `json:"userId" validate:"required"`
	BulkCartItem
}

type BulkCartItem struct {
	ID       interface{} `json:"_id,omitempty"`
	Details  []CartItem  `json:"details" validate:"required"`
	BranchId string      `json:"branchId,omitempty" validate:"required"`
	CartId   string      `json:"cartId,omitempty" validate:"required"`
	Status   string      `json:"status,omitempty" validate:"required"`
	// update flag
	IsUpdate bool `json:"isUpdate,omitempty"`
}

type CartItem struct {
	ID        interface{} `json:"_id,omitempty"`
	CartId    string      `json:"cartId,omitempty" validate:"required"`
	BranchId  string      `json:"branchId,omitempty" validate:"required"`
	ProductId string      `json:"productId,omitempty" validate:"required"`
	VariantId string      `json:"variantId,omitempty"`
	Quantity  *int        `json:"quantity,omitempty"`
	Status    string      `json:"status,omitempty" validate:"required"`
	ParentId  string      `json:"parentId,omitempty"`
	CreatedAt *time.Time  `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt *time.Time  `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`

	// product data
	Product *p.Product `json:"product,omitempty"`

	// update flag
	IsUpdate bool `json:"isUpdate,omitempty"`

	// scan barcode
	Sku string `json:"sku,omitempty"`

	// add ons
	Children   []CartItem `json:"children,omitempty"`
	TotalPrice float64    `json:"totalPrice,omitempty"` // for product price * item quantity

	// for referencing the custom price and added item
	RelatedProductId string          `json:"relatedProductId,omitempty"`
	ChildrenMap      map[string]bool `json:"childrenMap,omitempty"`
}

func (data *BulkCartItem) Unmarshal(d BulkCartItemUpdate) error {
	bytes, err := json.Marshal(d)
	if err != nil {
		return err
	}
	err = json.Unmarshal(bytes, data)
	if err != nil {
		return err
	}
	return nil
}

func (data *CartItem) Unmarshal(response s.Response) error {
	bytes, err := json.Marshal(response.Data)
	if err != nil {
		return err
	}
	err = json.Unmarshal(bytes, data)
	if err != nil {
		return err
	}
	return nil
}

func UnmarshalArray(data *[]CartItem, response s.Response) error {
	bytes, err := json.Marshal(response.Data)
	if err != nil {
		return err
	}
	err = json.Unmarshal(bytes, data)
	if err != nil {
		return err
	}
	return nil
}

func UnmarshalResponse(response s.Response) (data CartItem, err error) {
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

func UnmarshalMany(resp s.Response) (data []CartItem, err error) {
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

func (data *CartItem) Save() (statusCode int, err error) {
	ID := data.ID
	if ID == nil {
		request := s.Request{
			Uri:    cfg.Services[module] + "/api/v1/" + module,
			Method: "POST",
			Body:   data,
		}
		res, err := request.Consume()
		statusCode = res.StatusCode
		if err != nil {
			return statusCode, err
		}

		data.Unmarshal(res)
	} else {
		request := s.Request{
			Uri:    cfg.Services[module] + "/api/v1/" + module + "/" + fmt.Sprint(ID),
			Method: "PUT",
			Body:   data,
		}
		res, err := request.Consume()
		statusCode = res.StatusCode
		if err != nil {
			return statusCode, err
		}

		data.Unmarshal(res)
	}

	return statusCode, err
}

func (data *BulkCartItem) BulkSave() (rd []CartItem, statusCode int, err error) {
	method := "POST"
	if data.IsUpdate {
		method = "PUT"
	}

	test := []m.BsonMap{}

	for _, v := range data.Details {
		test = append(test, m.BsonMap{
			"cartId":    data.CartId,
			"branchId":  data.BranchId,
			"productId": v.ProductId,
			"variantId": v.VariantId,
			"quantity":  v.Quantity,
			"status":    v.Status,
		})
	}

	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/bulk",
		Method: method,
		Body:   test,
	}
	res, err := request.Consume()
	statusCode = res.StatusCode
	if err != nil {
		return nil, statusCode, err
	}

	rd, err = UnmarshalMany(res)

	return rd, statusCode, err
}

func Raw(filter, projection m.BsonMap, pagination *h.SortPagination) (s.Response, error) {
	proj := m.BsonMap{
		"_id":              1,
		"productId":        1,
		"variantId":        1,
		"quantity":         1,
		"parentId":         1,
		"relatedProductId": 1,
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

func FindOne(filter, projection m.BsonMap) (data CartItem, statusCode int, err error) {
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

func FindMany(filter, projection m.BsonMap, pagination *h.SortPagination) (data []CartItem, statusCode int, err error) {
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

func List(filter, projection m.BsonMap, pagination *h.SortPagination) (data []CartItem, statusCode int, err error) {
	return FindMany(filter, projection, pagination)
}

func DeleteMany(ids []string) (statusCode int, err error) {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/bulk",
		Method: "DELETE",
		Body: m.MultipleId{
			ID: ids,
		},
	}

	response, err := request.Consume()

	return response.StatusCode, err
}
