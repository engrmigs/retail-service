package contact

import (
	"encoding/json"
	"time"

	"github.com/kataras/iris/v12"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"
	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
)

const (
	module = "contacts"
)

type PartialContact struct {
	ContactType  string `json:"contactType,omitempty" example:"mobile" validate:"required"`
	ContactValue string `json:"contactValue,omitempty" example:"09123456789" validate:"required"`
	Primary      *bool  `json:"primary,omitempty" validate:"required"`
}

type Contact struct {
	ID           interface{} `json:"_id,omitempty" url:"_id"`
	Model        string      `json:"model,omitempty" url:"model" example:"branch" validate:"required"`
	ReferenceId  string      `json:"referenceId,omitempty" url:"referenceId" example:"65cc60a08c9fce770911f972" validate:"required"`
	ContactType  string      `json:"contactType,omitempty" example:"mobile" validate:"required"`
	ContactValue string      `json:"contactValue,omitempty" example:"09123456789" validate:"required"`
	Primary      *bool       `json:"primary,omitempty" validate:"required"`
	CreatedAt    *time.Time  `json:"createdAt,omitempty" url:"-"`
	UpdatedAt    *time.Time  `json:"updatedAt,omitempty" url:"-"`
}

func UnmarshalPartialContactsArray(arr *[]PartialContact, response *s.Response) error {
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

func (s *PartialContact) ToContact() (ct Contact, err error) {
	bytes, err := json.Marshal(s)
	if err != nil {
		return
	}
	err = json.Unmarshal(bytes, &ct)
	if err != nil {
		return
	}
	return
}

func (s *PartialContact) UnmarshalResponse(response *s.Response) error {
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

func (s *Contact) UnmarshalResponse(response *s.Response) error {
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

func UnmarshalArray(arr *[]Contact, response *s.Response) error {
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

func UnmarshalResponse(response s.Response) (data Contact, err error) {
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

func UnmarshalMany(resp s.Response) (data []Contact, err error) {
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

func FindOneByReferenceId(ctx iris.Context, id string) (s.Response, error) {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/filter?referenceId=" + id,
		Method: "GET",
	}
	request.Header = s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")}

	return request.Consume()
}

func FindByReferenceId(id, token string) (s.Response, error) {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "?model=branch&referenceId=" + id,
		Method: "GET",
	}
	request.Header = s.Header{Authorization: token}

	return request.Consume()
}

func GetIdsByReferenceId(ctx iris.Context, id string) (ids []string, err error) {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/raw",
		Method: "POST",
		Body: m.RawData{
			Data: m.BsonMap{
				"referenceId": id,
			},
			Projection: &m.BsonMap{
				"_id": 1,
			},
			Meta: &h.SortPagination{},
		},
	}
	request.Header = s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")}
	res, err := request.Consume()
	if err != nil {
		return
	}
	bytes, err := json.Marshal(res.Data)
	if err != nil {
		return
	}

	data := []Contact{}
	err = json.Unmarshal(bytes, &data)
	for _, c := range data {
		ids = append(ids, c.ID.(string))
	}
	return
}

func (a *Contact) Insert(ctx iris.Context) (s.Response, error) {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module,
		Method: "POST",
		Body:   h.StructToMap(a, "json", true),
	}
	request.Header = s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")}

	return request.Consume()
}

func InsertMany(ctx iris.Context, a []Contact, model, refId string) (s.Response, error) {
	arr := []map[string]interface{}{}
	for _, c := range a {
		m := h.StructToMap(c, "json", false)
		m["model"] = model
		m["referenceId"] = refId
		arr = append(arr, m)

	}
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/bulk",
		Method: "POST",
		Body:   arr,
	}
	request.Header = s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")}

	return request.Consume()
}

func (a *Contact) Update(ctx iris.Context) (s.Response, error) {
	b := h.StructToMap(a, "json", false)
	delete(b, "_id")
	delete(b, "model")
	delete(b, "referenceId")
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/" + a.ID.(string),
		Method: "PUT",
		Body:   b,
	}
	request.Header = s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")}

	return request.Consume()
}

func DeleteManyByIds(ctx iris.Context, ids []string) error {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/bulk",
		Method: "DELETE",
		Body: m.MultipleId{
			ID: ids,
		},
	}
	request.Header = s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")}
	_, err := request.Consume()
	return err
}

func DeleteByReferenceId(ctx iris.Context, refId string) error {
	ids, err := GetIdsByReferenceId(ctx, refId)
	if err != nil {
		return err
	}

	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/bulk",
		Method: "DELETE",
		Body: m.MultipleId{
			ID: ids,
		},
	}
	_, err = request.Consume()
	return err
}

func Raw(filter, projection m.BsonMap, pagination *h.SortPagination, token string) (s.Response, error) {
	proj := m.BsonMap{
		"_id":          1,
		"referenceId":  1,
		"contactValue": 1,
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

func FindOne(filter, projection m.BsonMap, token string) (data Contact, statusCode int, err error) {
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

func FindMany(filter, projection m.BsonMap, pagination *h.SortPagination, token string) (data []Contact, statusCode int, err error) {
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
