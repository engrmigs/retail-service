package area_coverage

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/kataras/iris/v12"
	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"
	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
	srv "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services"
)

const Module = "discounts/area-coverages"

type DiscountAreaCoverage struct {
	ID                     interface{} `json:"_id,omitempty"`
	AreaId                 string      `json:"areaId,omitempty" validate:"required"`
	DiscountAreaCoverageId string      `json:"DiscountAreaCoverageId,omitempty" validate:"required"`
	CreatedAt              *time.Time  `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt              *time.Time  `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`

	// attached info
	AreaCode          string `json:"areaCode,omitempty" validate:"required"`
	RegionCode        string `json:"regionCode,omitempty" validate:"required"`
	AreaDescription   string `json:"areaDescription,omitempty" validate:"required"`
	RegionDescription string `json:"regionDescription,omitempty" validate:"required"`
}

func (s *DiscountAreaCoverage) UnmarshalResponse(response *s.Response) error {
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

func UnmarshalArray(arr *[]DiscountAreaCoverage, response *s.Response) error {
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

func Forward(ctx iris.Context) (s.Response, error) {
	return srv.ForwardToService(ctx, Module)
}

func FindById(ctx iris.Context, ID string) (data DiscountAreaCoverage, err error) {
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

func FindRaw(ctx iris.Context, raw m.RawData) (data []DiscountAreaCoverage, err error) {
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

func FindByIds(ctx iris.Context, ids []string) (data []DiscountAreaCoverage, err error) {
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

func FindOneByFilter(ctx iris.Context, filter DiscountAreaCoverage) (data DiscountAreaCoverage, err error) {
	request := s.Request{
		Header: s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")},
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/filter?" + ctx.Request().URL.Query().Encode(),
		Method: "POST",
		Body:   h.StructToMap(data, "json", false),
	}
	res, err := request.Consume()
	if err != nil {
		return
	}
	data.UnmarshalResponse(&res)
	return
}

func FindMany(ctx iris.Context, filter DiscountAreaCoverage, meta *h.SortPagination) (data []DiscountAreaCoverage, err error) {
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

func SearchMany(ctx iris.Context, search string, filter DiscountAreaCoverage, meta *h.SortPagination) (data []DiscountAreaCoverage, err error) {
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

func (data *DiscountAreaCoverage) Insert(ctx iris.Context) (err error) {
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

func Update(ctx iris.Context, ID string, input DiscountAreaCoverage) (data DiscountAreaCoverage, err error) {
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
