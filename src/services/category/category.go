package category

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/kataras/iris/v12"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"

	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
)

const (
	module = "categories"
)

type Category struct {
	ID              interface{} `json:"_id,omitempty" url:"_id"`
	ParentId        string      `json:"parentId,omitempty" url:"parentId" force:"empty"`
	Name            string      `json:"name,omitempty" url:"name" search:"true" validate:"required"`
	Description     string      `json:"description,omitempty" url:"description" validate:"required"`
	MediaId         string      `json:"mediaId,omitempty" url:"mediaId"`
	Status          string      `json:"status,omitempty" url:"status" validate:"required"`
	IsDefault       *bool       `json:"isDefault,omitempty" url:"isDefault"`
	Position        *int        `json:"position,omitempty" url:"position"`
	MetaTitle       string      `json:"metaTitle,omitempty" url:"metaTitle" validate:"required"`
	MetaDescription string      `json:"metaDescription,omitempty" url:"metaDescription" validate:"required"`
	MetaKeywords    []string    `json:"metaKeywords,omitempty" url:"metaKeywords" validate:"required"`
	FriendlyUrl     string      `json:"friendlyUrl,omitempty" url:"friendlyUrl"`
	ProjectId       string      `json:"projectId,omitempty" url:"projectId"`
	CreatedBy       string      `json:"createdBy,omitempty" url:"createdBy"`
	UpdatedBy       string      `json:"updatedBy,omitempty" url:"updatedBy"`
	CreatedAt       *time.Time  `json:"createdAt,omitempty" url:"-"`
	UpdatedAt       *time.Time  `json:"updatedAt,omitempty" url:"-"`

	Translation map[string]string `json:"translation,omitempty"`
	Children    []Category        `json:"children,omitempty"`
}

func (data *Category) Unmarshal(response s.Response) error {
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

func UnmarshalArray(data *[]Category, response s.Response) error {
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

func List(projectId string) (data []Category, statusCode int, err error) {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/map?projectId=" + projectId,
		Method: "GET",
	}

	response, err := request.Consume()
	statusCode = response.StatusCode
	if err != nil {
		return data, statusCode, err
	}

	err = UnmarshalArray(&data, response)

	return data, statusCode, err
}

func FindById(ctx iris.Context, id string) (data Category, err error) {
	if id == "" {
		err = errors.New("id is blank")
		return
	}
	request := s.Request{
		Header: s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")},
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/" + id,
		Method: "GET",
	}

	res, err := request.Consume()
	if err != nil {
		return
	}
	if res.StatusCode != iris.StatusOK {
		err = errors.New(res.Message)
		return
	}
	data.Unmarshal(res)

	return
}

func FindByIds(ctx iris.Context, ids []string, projection ...m.BsonMap) (response s.Response, err error) {
	project := m.BsonMap{}
	if projection != nil {
		project = projection[0]
	}
	request := s.Request{
		Header: s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")},
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/find-by-ids",
		Method: "POST",
		Body: m.MultipleId{
			ID:         ids,
			Projection: &project,
			Meta: &h.SortPagination{
				Limit: len(ids),
			},
		},
	}

	return request.Consume()
}
