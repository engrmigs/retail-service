package offline_payment_method

import (
	"encoding/json"
	"errors"

	"github.com/kataras/iris/v12"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"

	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
)

const (
	module = "offline-payment-methods"
)

type OfflinePaymentMethod struct {
	ID        interface{} `json:"_id,omitempty"`
	ProjectId string      `json:"projectId,omitempty" validate:"required"`
	Name      string      `json:"name,omitempty"`
	Type      string      `json:"type,omitempty"`
	Status    string      `json:"status,omitempty" validate:"required"`
	BranchIds []string    `json:"branchIds,omitempty" validate:"required"`

	// search
	Search string `json:"search,omitempty" url:"search"`

	// for refund
	InstallmentApp string `json:"installmentApp,omitempty"`
}

func List(filter OfflinePaymentMethod, pagination *h.SortPagination) (data []OfflinePaymentMethod, statusCode int, err error) {
	// remove branchIds filter
	bm := h.StructToMap(filter, "json", true)
	search := filter.Search
	if search != "" {
		delete(bm, "search")
		searchRegex := m.BsonMap{"$regex": search, "$options": "si"}
		bm["$or"] = []m.BsonMap{
			{"name": searchRegex},
		}
	}

	response, err := Raw(bm, nil, pagination)
	statusCode = response.StatusCode
	if err != nil {
		return data, statusCode, err
	}

	data, err = UnmarshalMany(response)
	if err != nil {
		return data, 500, err
	}
	meta := response.Meta
	if meta != nil {
		*pagination = *meta
	}

	return data, statusCode, err
}

func FindById(ID string) (data OfflinePaymentMethod, err error) {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/" + ID,
		Method: "GET",
	}
	res, err := request.Consume()

	if err != nil {
		return
	}
	data.UnmarshalResponse(&res)
	return data, nil
}

func FindByIds(ids []string, projection *m.BsonMap) (data []OfflinePaymentMethod, err error) {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/find-by-ids",
		Method: "POST",
		Body: m.MultipleId{
			ID:         ids,
			Projection: projection,
			Meta: &h.SortPagination{
				Limit: len(ids),
			},
		},
	}
	res, err := request.Consume()
	if err != nil {
		return
	}
	if res.StatusCode != iris.StatusOK {
		err = errors.New(res.Message)
		return
	}
	data, err = UnmarshalMany(res)
	return
}

func Raw(filter, projection m.BsonMap, pagination *h.SortPagination) (response s.Response, err error) {
	proj := m.BsonMap{
		"name": 1,
		"type": 1,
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

func UnmarshalMany(resp s.Response) (data []OfflinePaymentMethod, err error) {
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

func (data *OfflinePaymentMethod) UnmarshalResponse(response *s.Response) (err error) {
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
