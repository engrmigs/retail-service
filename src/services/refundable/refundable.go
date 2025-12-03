package refundable

import (
	"encoding/json"
	"time"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"

	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
	o "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/order"
)

const module = "refundables"

type Refundable struct {
	ID          interface{}        `json:"_id,omitempty"`
	OrderId     string             `json:"orderId,omitempty" validate:"required"`
	Transaction map[string]float64 `json:"transaction,omitempty" validate:"required"`
	CreatedAt   *time.Time         `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt   *time.Time         `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
}

func UnmarshalResponse(response s.Response) (data Refundable, err error) {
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

func UnmarshalMany(response s.Response) (data []Refundable, err error) {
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

func Raw(filter, projection m.BsonMap, pagination *h.SortPagination) (s.Response, error) {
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
		Body: m.RawData{
			Data:       filter,
			Projection: &proj,
			Meta:       pagination,
		},
	}

	return request.Consume()
}

func FindOne(filter, projection m.BsonMap) (data Refundable, statusCode int, err error) {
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

func FindMany(filter, projection m.BsonMap, pagination *h.SortPagination) (data []Refundable, statusCode int, err error) {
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

func List(filter, projection m.BsonMap, pagination *h.SortPagination) (data []Refundable, statusCode int, err error) {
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

func (data *Refundable) Insert() (err error) {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module,
		Method: "POST",
		Body:   *data,
	}
	res, err := request.Consume()
	if err != nil {
		return err
	}

	*data, err = UnmarshalResponse(res)

	return err
}

func (data Refundable) Update() (err error) {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/" + data.ID.(string),
		Method: "PUT",
		Body: Refundable{
			Transaction: data.Transaction,
		},
	}
	_, err = request.Consume()
	if err != nil {
		return err
	}

	return err
}

func UpdateAmounts(orderId string, cardNumberAmount map[string]float64, cashAmount float64) (err error) {
	if orderId != "" {
		// get refundable amounts
		ref, _, _ := FindOne(m.BsonMap{"orderId": orderId}, nil)
		transaction := ref.Transaction
		if len(transaction) > 0 {
			transaction[o.Cash] = h.GetMonetaryValue(transaction[o.Cash] - cashAmount) // reduce cash
			for k, v := range cardNumberAmount {
				transaction[k] = h.GetMonetaryValue(transaction[k] - v) // reduce specific card amount
			}
			return ref.Update()
		}
	}

	return nil
}
