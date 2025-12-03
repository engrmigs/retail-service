package cart_item

import (
	"fmt"
	"time"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"

	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
	mn "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/menu"
)

const (
	module = "menu-cart-items"
)

type MenuCartItem struct {
	ID        interface{} `json:"_id,omitempty"`
	CartId    string      `json:"cartId,omitempty" validate:"required"`
	BranchId  string      `json:"branchId,omitempty" validate:"required"`
	MenuId    string      `json:"menuId,omitempty" validate:"required"`
	Quantity  *int        `json:"quantity,omitempty"`
	Status    string      `json:"status,omitempty" validate:"required"`
	ParentId  string      `json:"parentId,omitempty"`
	CreatedAt *time.Time  `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt *time.Time  `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`

	// menu data
	Menu *mn.Menu `json:"menu,omitempty"`

	// scan barcode
	Sku string `json:"sku,omitempty"`

	// add ons
	TotalPrice float64 `json:"totalPrice,omitempty"` // for product price * item quantity
	SumPrice   float64 `json:"sumPrice,omitempty"`   // for product price * item quantity + related and custom recipes total price

	// for referencing the custom price and added item
	CustomRecipes  []mn.Recipe `json:"customRecipes,omitempty"`
	RelatedRecipes []mn.Recipe `json:"relatedRecipes,omitempty"`

	CustomRecipesMap  map[string]bool `json:"customRecipesMap,omitempty"`
	RelatedRecipesMap map[string]bool `json:"relatedRecipesMap,omitempty"`
}

func UnmarshalResponse(response s.Response) (data MenuCartItem, err error) {
	err = h.Copy(response.Data, &data)
	return data, err
}

func UnmarshalMany(response s.Response) (data []MenuCartItem, err error) {
	err = h.Copy(response.Data, &data)
	return data, err
}

func (data *MenuCartItem) Save() (statusCode int, err error) {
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

		h.Copy(res.Data, data)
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

		h.Copy(res.Data, data)
	}

	return statusCode, err
}

func Raw(filter, projection m.BsonMap, pagination *h.SortPagination) (s.Response, error) {
	proj := m.BsonMap{
		"_id":               1,
		"menuId":            1,
		"quantity":          1,
		"relatedRecipes":    1,
		"customRecipes":     1,
		"relatedRecipesMap": 1,
		"customRecipesMap":  1,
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

func FindOne(filter, projection m.BsonMap) (data MenuCartItem, statusCode int, err error) {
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

func FindMany(filter, projection m.BsonMap, pagination *h.SortPagination) (data []MenuCartItem, statusCode int, err error) {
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

func List(filter, projection m.BsonMap, pagination *h.SortPagination) (data []MenuCartItem, statusCode int, err error) {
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

func (data MenuCartItem) GetCustomRecipesVariantMap() map[string]string {
	temp := map[string]string{}
	for _, rcp := range data.CustomRecipes {
		temp[rcp.ID.(string)] = rcp.VariantId
	}

	return temp
}

func (data *MenuCartItem) GetCustomRecipesMap() {
	temp := map[string]bool{}
	for _, rcp := range data.CustomRecipes {
		rcpid := rcp.ID.(string) + rcp.VariantId
		if rcpid != "" {
			temp[rcpid] = true
		}
	}

	data.CustomRecipesMap = temp
}

func (data *MenuCartItem) GetRelatedRecipesMap() {
	temp := map[string]bool{}
	for _, rcp := range data.RelatedRecipes {
		rcpid := rcp.ID.(string) + rcp.VariantId
		if rcpid != "" {
			temp[rcpid] = true
		}
	}

	data.RelatedRecipesMap = temp
}
