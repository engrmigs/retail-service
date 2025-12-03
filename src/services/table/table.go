package table

import (
	"time"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"

	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
)

const Module = "tables"

type QrCode struct {
	BranchName string `json:"name"`
	BranchId   string `json:"branchId"`
	Url        string `json:"url"`
	Status     string `json:"status"`
}

type Table struct {
	ID        interface{} `json:"_id,omitempty"`
	ProjectId string      `json:"projectId,omitempty" url:"projectId" validate:"required"`
	BranchIds []string    `json:"branchIds,omitempty" url:"branchIds" validate:"required"`
	Number    *int        `json:"number,omitempty" url:"number"`
	Name      string      `json:"name,omitempty" url:"name" validate:"required"`
	Status    string      `json:"status,omitempty" url:"status" validate:"required"`
	CreatedAt *time.Time  `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt *time.Time  `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`

	// filter
	BranchId string `json:"branchId,omitempty" url:"branchId"`

	// new data
	QrCodes []QrCode `json:"qrCodes,omitempty"`
}

func UnmarshalResponse(response s.Response) (data Table, err error) {
	err = h.Copy(response.Data, &data)
	return data, err
}

func UnmarshalMany(response s.Response) (data []Table, err error) {
	err = h.Copy(response.Data, &data)
	return data, err
}

func Raw(filter, projection m.BsonMap, pagination *h.SortPagination) (s.Response, error) {
	proj := m.BsonMap{
		"_id":       1,
		"number":    1,
		"name":      1,
		"branchIds": 1,
		"status":    1,
		"createdAt": 1,
	}
	if len(projection) > 0 {
		proj = projection
	}
	delete(filter, "branchId") // make sure no branchId filter since this is raw
	request := s.Request{
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/raw",
		Method: "POST",
		Body: m.RawData{
			Data:       filter,
			Projection: &proj,
			Meta:       pagination,
		},
	}

	return request.Consume()
}

func FindOne(filter, projection m.BsonMap) (data Table, statusCode int, err error) {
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

func FindMany(filter, projection m.BsonMap, pagination *h.SortPagination) (data []Table, statusCode int, err error) {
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

func (data *Table) Insert() (err error) {
	request := s.Request{
		Uri:    cfg.Services[Module] + "/api/v1/" + Module,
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
