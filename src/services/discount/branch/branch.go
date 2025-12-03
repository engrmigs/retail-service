package branch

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
	b "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/branch"
)

const Module = "discounts/branches"

type DiscountBranch struct {
	ID         interface{} `json:"_id,omitempty"`
	BranchId   string      `json:"branchId,omitempty" validate:"required"`
	DiscountId string      `json:"discountId,omitempty" validate:"required"`
	CreatedAt  *time.Time  `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt  *time.Time  `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`

	// attached info
	Name      string `json:"name,omitempty"`
	StoreCode string `json:"storeCode,omitempty"`
}

func (s *DiscountBranch) UnmarshalResponse(response *s.Response) error {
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

func UnmarshalArray(arr *[]DiscountBranch, response *s.Response) error {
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

func (data *DiscountBranch) AttachLinkedData(ctx iris.Context) error {
	branch, _, err := b.FindById(data.BranchId, ctx.GetHeader("Authorization"))
	if err != nil {
		return err
	}
	data.Name = branch.Name
	data.StoreCode = branch.StoreCode
	return nil
}

func AttachLinkedDataArray(ctx iris.Context, data []DiscountBranch) error {
	branchIds := []string{}
	for i := range data {
		branchIds = append(branchIds, data[i].BranchId)
	}
	branches, _, err := b.FindByIds(branchIds, ctx.GetHeader("Authorization"))
	if err != nil {
		return err
	}
	branchMap := map[string]*b.Branch{}
	for i := range branches {
		branchMap[branches[i].ID.(string)] = &branches[i]
	}
	for i := range data {
		branch, ok := branchMap[data[i].BranchId]
		if !ok {
			continue
		}
		data[i].Name = branch.Name
		data[i].StoreCode = branch.StoreCode
	}
	return nil
}

func FindById(ctx iris.Context, ID string) (data DiscountBranch, err error) {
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

func FindRaw(ctx iris.Context, raw m.RawData) (data []DiscountBranch, err error) {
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

func FindByIds(ctx iris.Context, ids []string) (data []DiscountBranch, err error) {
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

func FindOneByFilter(ctx iris.Context, filter DiscountBranch) (data DiscountBranch, err error) {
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

func FindMany(ctx iris.Context, filter DiscountBranch, meta *h.SortPagination) (data []DiscountBranch, err error) {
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
	if res.StatusCode != iris.StatusOK {
		err = errors.New(res.Message)
		return
	}
	err = UnmarshalArray(&data, &res)
	if err != nil {
		return
	}
	*meta = *res.Meta
	return
}

func SearchMany(ctx iris.Context, search string, filter DiscountBranch, meta *h.SortPagination) (data []DiscountBranch, err error) {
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

func (data *DiscountBranch) Insert(ctx iris.Context) (err error) {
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

func InsertMany(ctx iris.Context, data []DiscountBranch) (err error) {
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
		return
	}
	return UnmarshalArray(&data, &res)
}

func Update(ctx iris.Context, ID string, input DiscountBranch) (data DiscountBranch, err error) {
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
