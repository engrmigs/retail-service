package role

import (
	"encoding/json"
	"time"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"
	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
	p "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/permission"
	prj "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/project"
)

const (
	module         = "roles"
	Success        = 200
	SupervisorCode = "SUPERVISOR"
)

type Role struct {
	ID                interface{} `json:"_id,omitempty" url:"_id"`
	Code              string      `json:"code,omitempty" url:"code"`
	Name              string      `json:"name,omitempty" url:"name" search:"true"`
	Status            string      `json:"status,omitempty" url:"status"`
	Project           *bool       `json:"project,omitempty" url:"project"`
	ProjectId         string      `json:"projectId,omitempty" url:"projectId"`
	OnlineIntegration *bool       `json:"onlineIntegration,omitempty" url:"onlineIntegration"`
	ReceivesNotif     *bool       `json:"receivesNotif,omitempty" url:"receivesNotif"`
	CreatedBy         string      `json:"createdBy,omitempty" url:"createdBy"`
	UpdatedBy         string      `json:"updatedBy,omitempty" url:"updatedBy"`
	BranchUser        *bool       `json:"branchUser,omitempty" url:"branchUser"`
	CreatedAt         *time.Time  `json:"createdAt,omitempty" url:"-"`
	UpdatedAt         *time.Time  `json:"updatedAt,omitempty" url:"-"`

	// insert and get
	Permissions    []p.Permission `json:"permissions,omitempty"`
	ProjectDetails *prj.Project   `json:"projectDetails,omitempty"`

	// search
	Search string `json:"search,omitempty" url:"search"`
}

func (data *Role) Unmarshal(response s.Response) error {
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

func UnmarshalResponse(response s.Response) (data Role, err error) {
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

func UnmarshalMany(resp s.Response) (data []Role, err error) {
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

func Raw(filter, projection m.BsonMap, pagination *h.SortPagination, token string) (s.Response, error) {
	proj := m.BsonMap{
		"_id":  1,
		"name": 1,
		"code": 1,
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

func FindOne(filter, projection m.BsonMap, token string) (data Role, statusCode int, err error) {
	response, err := Raw(filter, projection, nil, token)
	if err != nil {
		return data, statusCode, err
	}

	statusCode = response.StatusCode
	if statusCode == 200 {
		data, err = UnmarshalResponse(response)
	}

	return data, statusCode, err
}

func FindMany(filter, projection m.BsonMap, pagination *h.SortPagination, token string) (data []Role, statusCode int, err error) {
	response, err := Raw(filter, projection, pagination, token)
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
