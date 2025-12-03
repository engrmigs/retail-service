package device

import (
	"encoding/json"
	"fmt"
	"time"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"

	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
)

const (
	module = "devices"
)

var InUse = true

type Device struct {
	ID                  interface{} `json:"_id,omitempty"`
	ProjectId           string      `json:"projectId,omitempty" validate:"required" url:"projectId"`
	BranchId            string      `json:"branchId,omitempty" validate:"required" url:"branchId"`
	Status              string      `json:"status,omitempty" url:"status"`
	IsCurrentlyInUse    *bool       `json:"isCurrentlyInUse,omitempty" url:"isCurrentlyInUse"`
	Otp                 string      `json:"otp,omitempty" url:"otp"`
	IsOnboarded         *bool       `json:"isOnboarded,omitempty" url:"isOnboarded"`
	AssetTrackingNumber string      `json:"assetTrackingNumber,omitempty" validate:"required" url:"assetTrackingNumber"`
	SerialNumber        string      `json:"serialNumber,omitempty" validate:"required" url:"serialNumber"`
	PrivateKey          string      `json:"privateKey,omitempty" url:"privateKey"`
	BinarySecurityToken string      `json:"binarySecurityToken,omitempty" url:"binarySecurityToken"`
	Secret              string      `json:"secret,omitempty" url:"secret"`
	CreatedAt           *time.Time  `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt           *time.Time  `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`

	// search
	Search string `json:"search,omitempty" url:"search"`
}

type ZatcaLog struct {
	ID        interface{} `json:"_id,omitempty"`
	ProjectId string      `json:"projectId,omitempty" validate:"required" url:"projectId"`
	BranchId  string      `json:"branchId,omitempty" validate:"required" url:"branchId"`
	Path      string      `json:"path,omitempty" validate:"required"`
	Request   interface{} `json:"request,omitempty"`
	Response  interface{} `json:"response,omitempty"`
	CreatedAt *time.Time  `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt *time.Time  `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
}

func (data *Device) Unmarshal(response s.Response) error {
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

func UnmarshalResponse(response s.Response) (data Device, err error) {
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

func UnmarshalMany(resp s.Response) (data []Device, err error) {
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

func Raw(filter, projection m.BsonMap, pagination *h.SortPagination) (response s.Response, err error) {
	proj := m.BsonMap{
		"name": 1,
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

func FindOne(filter, projection m.BsonMap) (data Device, statusCode int, err error) {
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

func FindMany(filter, projection m.BsonMap, pagination *h.SortPagination) (data []Device, statusCode int, err error) {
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

func (data *Device) Save() (statusCode int, err error) {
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

func (data ZatcaLog) Save(token string) (response s.Response, err error) {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/logs",
		Method: "POST",
		Header: s.Header{Authorization: token},
		Body:   data,
	}

	return request.Consume()
}
