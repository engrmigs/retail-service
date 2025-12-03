package product

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/kataras/iris/v12"
	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"
	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
	srv "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services"
	p "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/product"
	// pv "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/product_variant"
)

const Module = "discounts/products"

type DiscountProduct struct {
	ID         interface{} `json:"_id,omitempty"`
	ProductId  string      `json:"productId,omitempty" validate:"required"`
	VariantId  string      `json:"variantId,omitempty"`
	DiscountId string      `json:"discountId,omitempty" validate:"required"`
	CreatedAt  *time.Time  `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt  *time.Time  `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`

	// attached info
	Name      string   `json:"name,omitempty" url:"name"`
	Sku       string   `json:"sku,omitempty" url:"sku"`
	MediaUrls []string `json:"mediaUrl,omitempty"`
}

func (s *DiscountProduct) UnmarshalResponse(response *s.Response) error {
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

func UnmarshalArray(arr *[]DiscountProduct, response *s.Response) error {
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

func (data *DiscountProduct) AttachLinkedData(ctx iris.Context) error {
	product, err := p.FindById(data.ProductId, nil)
	if err != nil {
		return err
	}
	data.Name = product.Name
	data.Sku = product.Sku
	// if data.VariantId != "" {
	// 	for i := range product.Variants {
	// 		if product.Variants[i].ID == nil {
	// 			continue
	// 		}
	// 		if product.Variants[i].ID.(string) == data.VariantId {
	// 			data.Sku = product.Variants[i].Sku
	// 		}
	// 	}
	// }

	// media, err := p.GetProductMedia(ctx, product.MediaIds)
	// if err != nil {
	// 	return err
	// }
	// data.MediaUrls = []string{}
	// for i := range media {
	// 	data.MediaUrls = append(data.MediaUrls, media[i].Url)
	// }
	return nil
}

func AttachLinkedDataArray(ctx iris.Context, data []DiscountProduct) error {
	productIds := []string{}
	for i := range data {
		productIds = append(productIds, data[i].ProductId)
	}
	if len(productIds) == 0 {
		return nil
	}
	products, err := p.FindByIds(productIds)
	// err = p.AttachVariantDataArray(ctx, products)
	if err != nil {
		log.Println(err)
	}

	productMap := map[string]*p.Product{}
	// variantMap := map[string]*pv.ProductVariant{}
	// mediaIds := []string{}
	for i := range products {
		productMap[products[i].ID.(string)] = &products[i]
		// 	for j := range products[i].Variants {
		// 		variantMap[products[i].Variants[j].ID.(string)] = &products[i].Variants[j]
		// 	}
		// 	mediaIds = append(mediaIds, products[i].MediaIds...)
		// }
		// mediaMap := map[string]string{}
		// media, err := p.GetProductMedia(ctx, mediaIds)
		// if err == nil {
		// 	for i := range media {
		// 		mediaMap[media[i].ID.(string)] = media[i].Url
		// 	}
	}
	for i := range data {
		product, ok := productMap[data[i].ProductId]
		if !ok {
			continue
		}
		data[i].Name = product.Name
		data[i].Sku = product.Sku
		// variant, ok := variantMap[data[i].VariantId]
		// if ok {
		// 	data[i].Sku = variant.Sku
		// }
		// data[i].MediaUrls = []string{}
		// for j := range product.MediaIds {
		// 	data[i].MediaUrls = append(data[i].MediaUrls, mediaMap[product.MediaIds[j]])
		// }
	}

	return nil
}

func FindById(ctx iris.Context, ID string) (data DiscountProduct, err error) {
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

func FindRaw(ctx iris.Context, raw m.RawData) (data []DiscountProduct, err error) {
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

func FindByIds(ctx iris.Context, ids []string) (data []DiscountProduct, err error) {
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

func FindOneByFilter(ctx iris.Context, filter DiscountProduct) (data DiscountProduct, err error) {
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

func FindMany(ctx iris.Context, filter DiscountProduct, meta *h.SortPagination) (data []DiscountProduct, err error) {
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

func SearchMany(ctx iris.Context, search string, filter DiscountProduct, meta *h.SortPagination) (data []DiscountProduct, err error) {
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

func (data *DiscountProduct) Insert(ctx iris.Context) (err error) {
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

func InsertMany(ctx iris.Context, data []DiscountProduct) (err error) {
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

func Update(ctx iris.Context, ID string, input DiscountProduct) (data DiscountProduct, err error) {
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
