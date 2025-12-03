package menu_category

import (
	"encoding/json"
	"errors"
	"math"
	"time"

	"github.com/kataras/iris/v12"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"

	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"

	md "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/media"
)

const (
	module = "menu-categories"
)

var DefaultProjection = m.BsonMap{
	"_id":      1,
	"parentId": 1,
	"name":     1,
	"mediaId":  1,
}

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

	// attach data
	ImageUrl string `json:"imageUrl,omitempty"`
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

func removeInactives(data []Category) []Category {
	arr := []Category{}
	for i := range data {
		if data[i].Status == "ACTIVE" {
			temp := data[i]
			temp.Children = removeInactives(temp.Children)
			arr = append(arr, temp)
		}
	}
	return arr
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

	data = removeInactives(data)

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

func UnmarshalResponse(response s.Response) (data Category, err error) {
	err = h.Copy(response.Data, &data)
	return data, err
}

func UnmarshalMany(response s.Response) (data []Category, err error) {
	err = h.Copy(response.Data, &data)
	return data, err
}

func Raw(filter, projection m.BsonMap, pagination *h.SortPagination) (s.Response, error) {
	proj := DefaultProjection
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

func FindOne(filter, projection m.BsonMap) (data Category, statusCode int, err error) {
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

func FindMany(filter, projection m.BsonMap, pagination *h.SortPagination) (data []Category, statusCode int, err error) {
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

func recursiveAttachChildren(parent Category, parentMap map[string][]Category) Category {
	parent.Children = parentMap[parent.ID.(string)]
	for i := range parent.Children {
		parent.Children[i] = recursiveAttachChildren(parent.Children[i], parentMap)
	}
	return parent
}

func ListV2(projectId string) (data []Category, statusCode int, err error) {
	data, statusCode, err = FindMany(
		m.BsonMap{
			"projectId": projectId,
			"status":    "ACTIVE",
		},
		nil,
		&h.SortPagination{
			SortBy:    "position",
			SortOrder: "asc",
			Limit:     math.MaxInt32,
		},
	)
	if err != nil {
		return
	}

	// attach images first
	mids := []string{}
	for _, a := range data {
		mids = append(mids, a.MediaId)
	}

	mediaMap, err := md.GetByIds(mids, m.BsonMap{"_id": 1, "url": 1})
	if err != nil {
		return data, 500, err
	}

	arr := []Category{}
	parentMap := map[string][]Category{}
	for i := range data {
		mid := data[i].MediaId
		if mid != "" {
			data[i].MediaId = ""
			data[i].ImageUrl = mediaMap[mid].Url
		}

		if data[i].ParentId == "" {
			arr = append(arr, data[i])
		} else {
			parentMap[data[i].ParentId] = append(parentMap[data[i].ParentId], data[i])
		}
	}
	for i := range arr {
		arr[i] = recursiveAttachChildren(arr[i], parentMap)
	}

	return arr, statusCode, err
}
