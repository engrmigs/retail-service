package discount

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
	srv "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services"
	pm "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/offline_payment_method"
)

const Module = "discounts"

type ProductInput struct {
	ProductId string `json:"productId,omitempty"`
	VariantId string `json:"variantId,omitempty"`
	Quantity  *int   `json:"quantity,omitempty"`
}

type ActiveDate struct {
	Start *time.Time `json:"start" example:"2024-01-01T00:00:00+08:00" url:"-"`
	End   *time.Time `json:"end" example:"2024-01-01T00:00:00+08:00" url:"-"`
}
type Discount struct {
	ID                    interface{} `json:"_id,omitempty"`
	ProjectId             string      `json:"projectId,omitempty" validate:"required"`
	Name                  string      `json:"name,omitempty" validate:"required"`
	DiscountCode          string      `json:"discountCode,omitempty"`
	IsAutomatic           *bool       `json:"isAutomatic,omitempty" validate:"required"`
	Type                  string      `json:"type,omitempty" validate:"required"`
	Value                 *float64    `json:"value,omitempty"`
	AppliesTo             string      `json:"appliesTo,omitempty"`
	MinRequirement        string      `json:"minRequirement,omitempty"`
	MinAmount             *float64    `json:"minAmount,omitempty"`
	MinQuantity           *int        `json:"minQuantity,omitempty"`
	CustomerEligibility   string      `json:"customerEligibility,omitempty"`
	UsageLimit            *int        `json:"usageLimit,omitempty"`
	UsageLimitPerCustomer *int        `json:"usageLimitPerCustomer,omitempty"`
	PaymentMethod         interface{} `json:"paymentMethod,omitempty"`
	ActiveDate            *ActiveDate `json:"activeDate,omitempty" validate:"required"`
	Status                string      `json:"status,omitempty"`
	CreatedAt             *time.Time  `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt             *time.Time  `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`

	// creation data
	AreaIds          []string       `json:"areaIds,omitempty"`
	BranchIds        []string       `json:"branchIds,omitempty"`
	ProductIds       []ProductInput `json:"productIds,omitempty"`
	FreeItemIds      []ProductInput `json:"freeItemIds,omitempty"`
	CategoryIds      []string       `json:"categoryIds,omitempty"`
	CustomerIds      []string       `json:"customerIds,omitempty"`
	CustomerGroupIds []string       `json:"customerGroupIds,omitempty"`

	// tracking data
	Usage *int `json:"usage,omitempty"`

	// new fields
	MenuCategoryIds []string `json:"menuCategoryIds,omitempty"`
	MenuIds         []string `json:"menuIds,omitempty"`
}

func (s *Discount) UnmarshalResponse(response *s.Response) error {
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

func UnmarshalArray(arr *[]Discount, response *s.Response) error {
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

func (discount *Discount) AttachPaymentInfo(ctx iris.Context) error {
	paymentMethodIds := []string{}
	bytes, err := json.Marshal(discount.PaymentMethod)
	if err != nil {
		return err
	}
	err = json.Unmarshal(bytes, &paymentMethodIds)
	if err != nil {
		return err
	}
	paymentMethods, err := pm.FindByIds(paymentMethodIds,
		&m.BsonMap{
			"name": 1,
			"type": 1,
		})
	if err != nil {
		return err
	}
	discount.PaymentMethod = paymentMethods
	return nil
}

func FindById(ctx iris.Context, ID string) (data Discount, err error) {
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

func FindRaw(ctx iris.Context, raw m.RawData) (data []Discount, err error) {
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
	if res.StatusCode != iris.StatusOK {
		err = errors.New(res.Message)
		return
	}
	UnmarshalArray(&data, &res)
	*raw.Meta = *res.Meta
	return
}

func FindByIds(ctx iris.Context, ids []string) (data []Discount, err error) {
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

func FindOneByFilter(ctx iris.Context, filter Discount) (data Discount, err error) {
	request := s.Request{
		Header: s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")},
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/filter",
		Method: "POST",
		Body:   h.StructToMap(filter, "json", false),
	}
	res, err := request.Consume()
	if err != nil {
		return
	}

	if res.StatusCode != iris.StatusOK {
		err = errors.New(res.Message)
		return
	}
	data.UnmarshalResponse(&res)
	return
}

func FindMany(ctx iris.Context, filter Discount, meta *h.SortPagination) (data []Discount, err error) {
	values := ctx.Request().URL.Query()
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
	if err != nil {
		return
	}
	*meta = *res.Meta
	return
}

func SearchMany(ctx iris.Context, search string, filter Discount, meta *h.SortPagination) (data []Discount, err error) {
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

func (data *Discount) Insert(ctx iris.Context) (err error) {
	request := s.Request{
		Header: s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")},
		Uri:    cfg.Services[Module] + "/api/v1/" + Module,
		Method: "POST",
		Body:   h.StructToMap(data, "json", false),
	}
	res, err := request.Consume()
	if err != nil {
		return
	}
	if res.StatusCode != iris.StatusOK {
		err = errors.New(res.Message)
		return
	}
	data.UnmarshalResponse(&res)
	return nil
}

func Update(ctx iris.Context, ID string, input Discount) (data Discount, err error) {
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
