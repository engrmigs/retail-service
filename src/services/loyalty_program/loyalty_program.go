package loyalty_program

import (
	"encoding/json"
	"time"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"

	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
)

const module = "loyalty-programs"

var isAutomatic = true

type ActiveDate struct {
	Start *time.Time `json:"start" example:"2024-01-01T00:00:00+08:00" url:"-"`
	End   *time.Time `json:"end" example:"2024-01-01T00:00:00+08:00" url:"-"`
}

type LoyaltyProgram struct {
	ID                  interface{} `json:"_id,omitempty"`
	ProjectId           string      `json:"projectId,omitempty" validate:"required"`
	BranchIds           []string    `json:"branchIds,omitempty"`
	Name                string      `json:"name,omitempty" validate:"required"`
	Description         string      `json:"description,omitempty"`
	FeaturedImage       interface{} `json:"featuredImage,omitempty" url:"-"`
	ThumbnailImage      interface{} `json:"thumbnailImage,omitempty" url:"-"`
	Type                string      `json:"type,omitempty" validate:"required"`
	TierName            string      `json:"tierName,omitempty"`
	TierLevel           *int        `json:"tierLevel,omitempty"`
	CustomerEligibility []string    `json:"customerEligibility,omitempty"`
	CustomerIds         []string    `json:"customerId,omitempty"`
	CustomerGroupIds    []string    `json:"customerGroupIds,omitempty"`
	CollectionFactor    float64     `json:"collectionFactor,omitempty"`
	Status              string      `json:"status,omitempty" validate:"required"`
	ActiveDate          *ActiveDate `json:"activeDate,omitempty" validate:"required"`
	IsLimitedTime       *bool       `json:"isLimitedTime,omitempty" validate:"required"`
	IsAutomatic         *bool       `json:"isAutomatic,omitempty" validate:"required"`
	AppliesTo           string      `json:"appliesTo,omitempty"`
	MinRequirement      []string    `json:"minRequirement,omitempty"`
	MinAmount           float64     `json:"minAmount,omitempty"`
	MinQuantity         *int        `json:"minQuantity,omitempty"`
	MinOrder            *int        `json:"minOrder,omitempty"`
	UsageLimit          *int        `json:"usageLimit,omitempty"`
	CustomerLimit       *int        `json:"customerLimit,omitempty"`
	CustomerPointsLimit *int        `json:"customerPointsLimit,omitempty"`
	Usage               *int        `json:"usage,omitempty"`
	IsFeatured          *bool       `json:"isFeatured,omitempty"`
	CreatedAt           *time.Time  `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt           *time.Time  `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
}

func UnmarshalResponse(response s.Response) (data LoyaltyProgram, err error) {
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

func UnmarshalMany(resp s.Response) (data []LoyaltyProgram, err error) {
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
		"_id":       1,
		"autoClaim": 1,
		"variantId": 1,
		"quantity":  1,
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

func FindOne(filter, projection m.BsonMap) (data LoyaltyProgram, statusCode int, err error) {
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

func FindMany(filter, projection m.BsonMap, pagination *h.SortPagination) (data []LoyaltyProgram, statusCode int, err error) {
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
