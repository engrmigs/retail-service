package permission

import (
	"encoding/json"
	"time"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"
	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
)

const (
	module = "permissions"
)

var Enabled = 1

type Permission struct {
	ID        interface{} `json:"_id,omitempty" url:"_id"`
	ModuleId  string      `json:"moduleId,omitempty" url:"moduleId"`
	RoleId    string      `json:"roleId,omitempty" url:"roleId"`
	Create    *int        `json:"create,omitempty" url:"create"`
	Read      *int        `json:"read,omitempty" url:"read"`
	Update    *int        `json:"update,omitempty" url:"update"`
	Delete    *int        `json:"delete,omitempty" url:"delete"`
	CreatedAt *time.Time  `json:"createdAt,omitempty" url:"-"`
	UpdatedAt *time.Time  `json:"updatedAt,omitempty" url:"-"`
}

type PermissionModule struct {
	Name   string `json:"name"`
	Create *int   `json:"create"`
	Read   *int   `json:"read"`
	Update *int   `json:"update"`
	Delete *int   `json:"delete"`
}

func (p *Permission) Unmarshal(mdl m.Model) error {
	bytes, err := json.Marshal(mdl.Data)
	if err != nil {
		return err
	}
	err = json.Unmarshal(bytes, p)
	if err != nil {
		return err
	}
	return nil
}

func FindByIds(ids []string) (response s.Response, err error) {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/find-by-ids",
		Method: "POST",
		Body: m.MultipleId{
			ID: ids,
			Projection: &m.BsonMap{
				"createdAt": 0,
				"updatedAt": 0,
			},
			Meta: &h.SortPagination{
				Limit: len(ids),
			},
		},
	}

	return request.Consume()
}
