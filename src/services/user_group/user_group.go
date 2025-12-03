package user_group

import (
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/kataras/iris/v12"
	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"
	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
)

const Module = "user-groups"

type UserGroup struct {
	ID          interface{} `json:"_id,omitempty" url:"_id"`
	ProjectId   string      `json:"projectId,omitempty" url:"projectId" validate:"required"`
	Name        string      `json:"name,omitempty" url:"name,omitempty" validate:"required"`
	Description string      `json:"description,omitempty" url:"code,omitempty"`
	Type        string      `json:"type,omitempty" url:"code,omitempty"`
	Status      string      `json:"status,omitempty" url:"status,omitempty" validate:"required"`
	CreatedAt   *time.Time  `json:"createdAt,omitempty" url:"-"`
	UpdatedAt   *time.Time  `json:"updatedAt,omitempty" url:"-"`
}

func (s *UserGroup) UnmarshalResponse(response *s.Response) error {
	bytes, err := json.Marshal(response.Data)
	if err != nil {
		return err
	}
	err = json.Unmarshal(bytes, &s)
	if err != nil {
		return err
	}
	return nil
}

func UnmarshalArray(arr *[]UserGroup, response *s.Response) error {
	bytes, err := json.Marshal(response.Data)
	if err != nil {
		return err
	}
	err = json.Unmarshal(bytes, arr)
	if err != nil {
		return err
	}
	return nil
}

func FindById(ctx iris.Context, ID string) (data UserGroup, err error) {
	request := s.Request{
		Header: s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")},
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/" + ID,
		Method: "GET",
		Body:   h.StructToMap(data, "json", false),
	}
	res, err := request.Consume()
	if err != nil {
		return
	}
	data.UnmarshalResponse(&res)
	return
}

func FindByIds(ctx iris.Context, ids []string) (data []UserGroup, err error) {
	request := s.Request{
		Header: s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")},
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/find-by-ids",
		Method: "POST",
		Body: m.MultipleId{
			ID: ids,
			Projection: &m.BsonMap{
				"user":      0,
				"createdAt": 0,
				"updatedAt": 0,
			},
			Meta: &h.SortPagination{
				Limit: len(ids),
			},
		},
	}

	res, err := request.Consume()
	if err != nil {
		return
	}
	if res.StatusCode != iris.StatusOK {
		err = errors.New(res.Message)
		return
	}
	UnmarshalArray(&data, &res)
	return
}

func FindOneByFilter(ctx iris.Context, filter UserGroup) (data UserGroup, err error) {
	query := ctx.Request().URL.Query()
	dataMap := h.StructToMap(filter, "json", true)
	for k, v := range dataMap {
		query.Add(k, v.(string))
	}
	request := s.Request{
		Header: s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")},
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/filter?" + query.Encode(),
		Method: "GET",
	}
	res, err := request.Consume()
	if err != nil {
		return
	}
	if res.StatusCode != 200 {
		errData := h.ErrorData{}
		bytes, _ := json.Marshal(res.Data)
		json.Unmarshal(bytes, &errData)
		err = errors.New(errData.Code + ":" + errData.Description)
		return
	}
	data.UnmarshalResponse(&res)
	return
}

func FindRaw(ctx iris.Context, bdy m.RawData) (data []UserGroup, err error) {
	values := ctx.Request().URL.Query()
	reqBody := h.StructToMap(bdy, "json", false)
	request := s.Request{
		Header: s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")},
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/raw" + "?" + values.Encode(),
		Method: "POST",
		Body:   reqBody,
	}
	res, err := request.Consume()
	if err != nil {
		return
	}
	UnmarshalArray(&data, &res)
	return
}

func FindMany(ctx iris.Context, filter UserGroup, meta *h.SortPagination) (data []UserGroup, err error) {
	values := ctx.Request().URL.Query()
	if meta != nil {
		values.Add("page", strconv.Itoa(meta.Page))
		values.Add("limit", strconv.Itoa(meta.Limit))
	}
	bts, _ := json.Marshal(filter)
	filterMap := m.BsonMap{}
	json.Unmarshal(bts, &filterMap)
	for k, v := range filterMap {
		values.Add(k, v.(string))
	}

	request := s.Request{
		Header: s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")},
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "?" + values.Encode(),
		Method: "GET",
	}
	res, err := request.Consume()
	if err != nil {
		return
	}
	err = UnmarshalArray(&data, &res)
	*meta = *res.Meta
	return
}

func (data *UserGroup) Insert(ctx iris.Context) (err error) {
	request := s.Request{
		Header: s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")},
		Uri:    cfg.Services[Module] + "/api/v1/" + Module,
		Method: "POST",
		Body:   h.StructToMap(data, "json", false),
	}
	res, err := request.Consume()
	if err != nil {
		return err
	}
	data.UnmarshalResponse(&res)
	return nil
}

func Update(ctx iris.Context, ID string, input UserGroup) (data UserGroup, err error) {
	request := s.Request{
		Header: s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")},
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/" + ID,
		Method: "PUT",
		Body:   h.StructToMap(input, "json", false),
	}
	res, err := request.Consume()
	if err != nil {
		return
	}
	data.UnmarshalResponse(&res)
	return
}

func DeleteById(ctx iris.Context, ID string) (err error) {
	request := s.Request{
		Header: s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")},
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/" + ID,
		Method: "DELETE",
	}
	_, err = request.Consume()
	return
}
