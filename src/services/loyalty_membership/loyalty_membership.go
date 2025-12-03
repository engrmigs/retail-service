package loyalty_membership

import (
	"encoding/json"
	"time"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"

	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
)

const (
	module = "loyalty-memberships"
)

var InBound, OutBound = 1, 2

type LoyaltyMembership struct {
	ID           interface{}            `json:"_id,omitempty"`
	ProjectId    string                 `json:"projectId,omitempty" validate:"required"`
	UserId       string                 `json:"userId,omitempty" validate:"required"`
	MembershipId string                 `json:"membershipId,omitempty" validate:"required"`
	Points       *int                   `json:"points,omitempty"`
	Status       string                 `json:"status,omitempty" validate:"required"`
	TierName     string                 `json:"tierName,omitempty"`
	TierLevel    *int                   `json:"tierLevel,omitempty"`
	Meta         map[string]interface{} `json:"meta,omitempty"`
	ExpiryDate   *time.Time             `json:"exipryDate,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	CreatedAt    *time.Time             `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt    *time.Time             `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`

	// for return
	FullName     string `json:"fullName,omitempty" url:"-"`
	MobileNumber string `json:"mobileNumber,omitempty" url:"-"`
}

type LoyaltyPointsLog struct {
	ID                  interface{} `json:"_id,omitempty"`
	ProjectId           string      `json:"projectId,omitempty"  url:"projectId" validate:"required"`
	LoyaltyMembershipId string      `json:"loyaltyMembershipId,omitempty" url:"loyaltyMembershipId" validate:"required"`
	Points              *int        `json:"points,omitempty" validate:"required"`
	Movement            *int        `json:"movement,omitempty" url:"movement" validate:"required"`
	ReferenceId         string      `json:"referenceId,omitempty" url:"referenceId" validate:"required"`
	CreatedAt           *time.Time  `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt           *time.Time  `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
}

func UnmarshalResponse(response s.Response) (data LoyaltyMembership, err error) {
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

func UnmarshalMany(response s.Response) (data []LoyaltyMembership, err error) {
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
		"_id":          1,
		"userId":       1,
		"membershipId": 1,
		"points":       1,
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

func FindOne(filter, projection m.BsonMap) (data LoyaltyMembership, statusCode int, err error) {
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

func FindMany(filter, projection m.BsonMap, pagination *h.SortPagination) (data []LoyaltyMembership, statusCode int, err error) {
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

func List(filter, projection m.BsonMap, pagination *h.SortPagination) (data []LoyaltyMembership, statusCode int, err error) {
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

func (data *LoyaltyMembership) Insert() (err error) {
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

func (data LoyaltyPointsLog) Move() (err error) {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/update-points",
		Method: "POST",
		Body:   data,
	}
	_, err = request.Consume()
	if err != nil {
		return err
	}

	return err
}
