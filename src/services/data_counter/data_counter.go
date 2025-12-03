package data_counter

import (
	"encoding/json"
	"strconv"
	"time"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"

	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
)

const (
	module            = "data-counters"
	OrderInvoice      = "order-invoice"
	LoyaltyMembership = "loyalty-membership"
	Customer          = "customer"
	DebitNotice       = "debit-notice"
	CreditNotice      = "credit-notice"
	Order             = "order"
	DraftOrder        = "draft-order"
	ReturnOrder       = "return-order"
	ReprocessOrder    = "reprocess-order"
	Device            = "device"
)

var OrderModels = map[string]bool{
	Order:          true,
	DraftOrder:     true,
	ReturnOrder:    true,
	ReprocessOrder: true,
}

type DataCounter struct {
	ID        interface{} `json:"_id,omitempty"`
	ProjectId string      `json:"projectId,omitempty" validate:"required" url:"projectId"`
	Model     string      `json:"model,omitempty" validate:"required" url:"model"`
	Increment float64     `json:"increment,omitempty" validate:"required"`
	Value     float64     `json:"value,omitempty" validate:"required"`
	CreatedAt *time.Time  `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt *time.Time  `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
}

func UnmarshalResponse(response s.Response) (data DataCounter, err error) {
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

func UnmarshalMany(response s.Response) (data []DataCounter, err error) {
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

func Raw(token string, filter, projection m.BsonMap, pagination *h.SortPagination) (s.Response, error) {
	proj := m.BsonMap{
		"_id":         1,
		"transaction": 1,
	}
	if len(projection) > 0 {
		proj = projection
	}
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/raw",
		Method: "POST",
		Header: s.Header{Authorization: token},
		Body: m.RawData{
			Data:       filter,
			Projection: &proj,
			Meta:       pagination,
		},
	}

	return request.Consume()
}

func FindOne(token string, filter, projection m.BsonMap) (data DataCounter, statusCode int, err error) {
	response, err := Raw(token, filter, projection, nil)
	if err != nil {
		return data, statusCode, err
	}

	statusCode = response.StatusCode
	if statusCode == 200 {
		data, err = UnmarshalResponse(response)
	}

	return data, statusCode, err
}

func FindMany(token string, filter, projection m.BsonMap, pagination *h.SortPagination) (data []DataCounter, statusCode int, err error) {
	response, err := Raw(token, filter, projection, pagination)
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

func List(token string, filter, projection m.BsonMap, pagination *h.SortPagination) (data []DataCounter, statusCode int, err error) {
	return FindMany(token, filter, projection, pagination)
}

func DeleteMany(token string, ids []string) (statusCode int, err error) {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/bulk",
		Method: "DELETE",
		Header: s.Header{Authorization: token},
		Body: m.MultipleId{
			ID: ids,
		},
	}

	response, err := request.Consume()

	return response.StatusCode, err
}

func (data *DataCounter) Initiate(token string) (err error) {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/initiate",
		Method: "POST",
		Header: s.Header{Authorization: token},
		Body:   *data,
	}
	res, err := request.Consume()
	if err != nil {
		return err
	}

	*data, err = UnmarshalResponse(res)

	return err
}

func Get(token, model string) (data DataCounter, err error) {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/" + model,
		Method: "GET",
		Header: s.Header{Authorization: token},
	}
	res, err := request.Consume()
	if err != nil {
		return data, err
	}

	return UnmarshalResponse(res)
}

func (data DataCounter) GetStringValue() string {
	return strconv.FormatFloat(data.Value, 'f', -1, 64)
}
