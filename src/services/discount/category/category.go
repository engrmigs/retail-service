package category

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/kataras/iris/v12"
	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"
	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
	srv "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services"
	c "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/category"
	md "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/media"
)

const Module = "discounts/categories"

type DiscountCategory struct {
	ID         interface{} `json:"_id,omitempty"`
	CategoryId string      `json:"categoryId,omitempty" validate:"required"`
	DiscountId string      `json:"discountId,omitempty" validate:"required"`
	CreatedAt  *time.Time  `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt  *time.Time  `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`

	// attached info
	Name        string `json:"name,omitempty" url:"name" search:"true"`
	Description string `json:"description,omitempty" url:"description"`
	MediaUrl    string `json:"mediaUrl,omitempty"`
}

func (s *DiscountCategory) UnmarshalResponse(response *s.Response) error {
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

func UnmarshalArray(arr *[]DiscountCategory, response *s.Response) error {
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

func (data *DiscountCategory) AttachLinkedData(ctx iris.Context) error {
	category, err := c.FindById(ctx, data.CategoryId)
	if err != nil {
		return err
	}
	data.Name = category.Name
	data.Description = category.Description
	if category.MediaId != "" {
		mediaRes, _ := md.FindById(category.MediaId)
		if mediaRes.StatusCode == iris.StatusOK {
			media := md.Media{}
			media.UnmarshalResponse(&mediaRes)
			if media.Url != "" {
				data.MediaUrl = media.Url
			}
		}
	}
	return nil
}

func AttachLinkedDataArray(ctx iris.Context, data []DiscountCategory) error {
	categoryIds := []string{}
	for i := range data {
		categoryIds = append(categoryIds, data[i].CategoryId)
	}
	categoryRes, err := c.FindByIds(ctx, categoryIds)
	if err != nil {
		return err
	}
	if categoryRes.StatusCode != iris.StatusOK {
		return errors.New(categoryRes.Message)
	}
	categories := []c.Category{}
	c.UnmarshalArray(&categories, categoryRes)
	categoryMap := map[string]*c.Category{}
	for i := range categories {
		categoryMap[categories[i].ID.(string)] = &categories[i]
	}
	mediaIds := []string{}
	mediaIdMap := map[string]string{}
	for i := range data {
		category, ok := categoryMap[data[i].CategoryId]
		if !ok {
			continue
		}
		data[i].Name = category.Name
		data[i].Description = category.Name
		if category.MediaId != "" {
			mediaIds = append(mediaIds, category.MediaId)
			mediaIdMap[data[i].CategoryId] = category.MediaId
		}
	}
	if len(mediaIds) > 0 {
		mediaRes, err := md.FindByIds(mediaIds, nil)
		if err != nil {
			return err
		}
		if mediaRes.StatusCode != iris.StatusOK {
			return errors.New(mediaRes.Message)
		}
		medias := []md.Media{}
		md.UnmarshalArray(&medias, &mediaRes)
		mediaMap := map[string]*md.Media{}
		for i := range medias {
			mediaMap[medias[i].ID.(string)] = &medias[i]
		}
		for i := range data {
			mediaId, mediaIdOk := mediaIdMap[data[i].CategoryId]
			if !mediaIdOk {
				continue
			}
			media, mediaOk := mediaMap[mediaId]
			if !mediaOk {
				continue
			}
			data[i].MediaUrl = media.Url
		}
	}

	return nil
}

func Forward(ctx iris.Context) (s.Response, error) {
	return srv.ForwardToService(ctx, Module)
}

func FindById(ctx iris.Context, ID string) (data DiscountCategory, err error) {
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

func FindRaw(ctx iris.Context, raw m.RawData) (data []DiscountCategory, err error) {
	values := ctx.Request().URL.Query()
	if raw.Meta != nil {
		values.Add("page", strconv.Itoa(raw.Meta.Page))
		values.Add("limit", strconv.Itoa(raw.Meta.Limit))
	}
	request := s.Request{
		Header: s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")},
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/raw" + "?" + values.Encode(),
		Method: "POST",
		Body:   h.StructToMap(raw, "json", false),
	}
	res, err := request.Consume()
	if err != nil {
		return
	}
	UnmarshalArray(&data, &res)
	*raw.Meta = *res.Meta
	return
}

func FindByIds(ctx iris.Context, ids []string) (data []DiscountCategory, err error) {
	request := s.Request{
		Header: s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")},
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/find-by-ids",
		Method: "POST",
		Body: m.MultipleId{
			ID: ids,
			Meta: &h.SortPagination{
				Limit: len(ids),
			},
		},
	}

	res, err := request.Consume()
	if err != nil {
		return
	}
	UnmarshalArray(&data, &res)
	return
}

func FindOneByFilter(ctx iris.Context, filter DiscountCategory) (data DiscountCategory, err error) {
	values := ctx.Request().URL.Query()
	filterMap := h.StructToMap(filter, "json", true)
	for k, v := range filterMap {
		values.Add(k, fmt.Sprint(v))
	}

	request := s.Request{
		Header: s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")},
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/filter?" + values.Encode(),
		Method: "GET",
	}
	res, err := request.Consume()
	if err != nil {
		return
	}
	data.UnmarshalResponse(&res)
	return
}

func FindMany(ctx iris.Context, filter DiscountCategory, meta *h.SortPagination) (data []DiscountCategory, err error) {
	values := ctx.Request().URL.Query()
	if meta != nil {
		values.Add("page", strconv.Itoa(meta.Page))
		values.Add("limit", strconv.Itoa(meta.Limit))
	}
	filterMap := h.StructToMap(filter, "json", true)
	for k, v := range filterMap {
		values.Add(k, fmt.Sprint(v))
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
	bytes, _ := json.Marshal(res.Meta)
	json.Unmarshal(bytes, meta)
	err = UnmarshalArray(&data, &res)
	if err != nil {
		return
	}
	*meta = *res.Meta
	return
}

func SearchMany(ctx iris.Context, search string, filter DiscountCategory, meta *h.SortPagination) (data []DiscountCategory, err error) {
	values := ctx.Request().URL.Query()
	if search != "" {
		values.Del("search")
		values.Add("search", search)
	}
	if meta != nil {
		values.Add("page", strconv.Itoa(meta.Page))
		values.Add("limit", strconv.Itoa(meta.Limit))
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
	bytes, _ := json.Marshal(res.Meta)
	json.Unmarshal(bytes, meta)
	err = UnmarshalArray(&data, &res)
	return
}

func (data *DiscountCategory) Insert(ctx iris.Context) (err error) {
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

func InsertMany(ctx iris.Context, data []DiscountCategory) (err error) {
	insertArray := []map[string]interface{}{}
	for i := range data {
		insertArray = append(insertArray, h.StructToMap(data[i], "json", false))
	}
	request := s.Request{
		Header: s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")},
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/bulk",
		Method: "POST",
		Body:   insertArray,
	}
	res, err := request.Consume()
	if err != nil {
		return err
	}
	if res.StatusCode != iris.StatusOK {
		err = errors.New(res.Message)
	}
	return UnmarshalArray(&data, &res)
}

func Update(ctx iris.Context, ID string, input DiscountCategory) (data DiscountCategory, err error) {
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

func DeleteManyById(ctx iris.Context, ids []string) (err error) {
	req := m.MultipleId{
		ID: ids,
	}
	request := s.Request{
		Header: s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")},
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/bulk",
		Method: "DELETE",
		Body:   req,
	}
	res, err := request.Consume()
	if err != nil {
		return
	}
	if res.StatusCode != iris.StatusOK {
		err = errors.New(res.Message)
	}
	return
}
