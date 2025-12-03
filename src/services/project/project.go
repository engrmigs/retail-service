package project

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/kataras/iris/v12"
	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"
	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
	srv "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services"
	a "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/address"
	c "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/contact"
)

const Module = "projects"

type Project struct {
	ID                       interface{}               `json:"_id,omitempty"`
	ClientName               string                    `json:"clientName,omitempty" url:"clientName,omitempty" example:"Test Client" search:"true" validate:"required"`
	Latitude                 *float64                  `json:"lat,omitempty" url:"lat,omitempty"`
	Longitude                *float64                  `json:"long,omitempty" url:"long,omitempty"`
	ClientAddress            *a.PartialAddress         `json:"clientAddress,omitempty" url:"-"`
	ClientContact            *c.PartialContact         `json:"clientContact,omitempty" url:"-"`
	Name                     string                    `json:"name,omitempty" url:"name,omitempty" example:"Project Name" validate:"required"`
	Status                   string                    `json:"status,omitempty" url:"status,omitempty" example:"active" validate:"required"`
	DomainNameUrl            string                    `json:"domainNameUrl,omitempty" url:"domainNameUrl,omitempty" example:""`
	CmsNameUrl               string                    `json:"cmsNameUrl,omitempty" url:"cmsNameUrl,omitempty" example:"" `
	Host                     string                    `json:"host,omitempty" url:"host,omitempty" example:"" `
	SearchEngineOptimization *SearchEngineOptimization `json:"seo,omitempty" url:"-"`
	Type                     string                    `json:"type,omitempty" url:"type,omitempty" example:"Standard E-commerce" validate:"required"`
	InventoryType            string                    `json:"inventoryType,omitempty" url:"inventoryType,omitempty" example:"Three way Inventory" validate:"required"`
	IndustryType             string                    `json:"industryType,omitempty" url:"industryType,omitempty" example:"Retail"`
	SubscriptionType         string                    `json:"subscriptionType,omitempty" url:"subscriptionType,omitempty" example:"Basic"`
	UseDefaultCategories     *bool                     `json:"useDefaultCategories,omitempty" url:"useDefaultCategories,omitempty" example:"true"`
	CreatedBy                string                    `json:"createdBy,omitempty" url:"createdBy"`
	CreatedAt                *time.Time                `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedBy                string                    `json:"updatedBy,omitempty" url:"updatedBy"`
	UpdatedAt                *time.Time                `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`

	// new fields
	CompanyName         string            `json:"companyName,omitempty" url:"companyName,omitempty" example:"Company Name"`
	RegistrationNumber  string            `json:"registrationNumber,omitempty" url:"registrationNumber,omitempty" example:"eabc-1023-hgfd"`
	VatNumber           float64           `json:"vatNumber,omitempty" url:"vatNumber,omitempty" example:"1000-3467-0001"`
	InvoiceNumber       string            `json:"invoiceNumber,omitempty" url:"invoiceNumber,omitempty" example:"1000-3467-0001"`
	DebitNoticeInvoice  string            `json:"debitNoticeInvoice,omitempty" url:"debitNoticeInvoice,omitempty" example:"1000-3467-0001"`
	CreditNoticeInvoice string            `json:"creditNoticeInvoice,omitempty" url:"creditNoticeInvoice,omitempty" example:"1000-3467-0001"`
	LogoUrl             string            `json:"logoUrl,omitempty" url:"logoUrl,omitempty" example:"https://google.com"`
	NameTranslation     map[string]string `json:"nameTranslation,omitempty" url:"nameTranslation,omitempty"`
	AddressTranslation  map[string]string `json:"addressTranslation,omitempty" url:"addressTranslation,omitempty"`

	// for invoice generation
	Address string `json:"address,omitempty"`

	IsZatcaEnabled *bool `json:"isZatcaEnabled,omitempty" url:"isZatcaEnabled,omitempty"`
}

type SearchEngineOptimization struct {
	Robots  string `json:"robots"`
	SiteMap string `json:"siteMap"`
}

func (s *Project) UnmarshalResponse(response *s.Response) error {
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

func UnmarshalArray(arr *[]Project, response *s.Response) error {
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

func UnmarshalMany(resp s.Response) (mds []Project, err error) {
	bytes, err := json.Marshal(resp.Data)
	if err != nil {
		return mds, err
	}
	err = json.Unmarshal(bytes, &mds)
	if err != nil {
		return mds, err
	}
	return mds, nil
}

func (p *Project) CreateApiRequest(method string, meta *h.SortPagination, paths ...string) (s.Request, error) {
	bm := h.StructToMap(p, "json", true, true)
	host := cfg.Services[Module]
	req := s.Request{
		Uri:    strings.Join([]string{host, "api", "v1", Module, strings.Join(paths, "/")}, "/"),
		Method: method,
	}
	if method != iris.MethodGet {
		if meta != nil {
			bm["meta"] = meta
		}
		req.Body = bm
	} else {
		queryParams := []string{}
		for k, v := range bm {
			switch reflect.TypeOf(v).Kind() {
			case reflect.String:
				queryParams = append(queryParams, k+"="+v.(string))
			case reflect.Int:
				queryParams = append(queryParams, k+"="+strconv.Itoa(v.(int)))
			case reflect.Bool:
				if v.(bool) {
					queryParams = append(queryParams, k+"=true")
				} else {
					queryParams = append(queryParams, k+"=false")
				}
			default:
				queryParams = append(queryParams, k+"="+fmt.Sprintf("%v", v))
			}
		}
		if meta != nil {
			queryParams = append(queryParams, "page="+strconv.Itoa(meta.Page))
			queryParams = append(queryParams, "limit="+strconv.Itoa(meta.Limit))
		}
		if len(queryParams) > 0 {
			req.Uri = req.Uri + "?" + strings.Join(queryParams, "&")
		}
	}
	return req, nil
}

func (p *Project) CreateRawApiRequest(sp *h.SortPagination) (s.Request, error) {
	bm := h.StructToMap(p, "json", true, true)
	host := cfg.Services[Module]
	return s.Request{
		Uri:    host + "/api/v1/" + Module + "/raw",
		Method: iris.MethodPost,
		Body: m.RawData{
			Data: bm,
			Meta: sp,
		},
	}, nil
}

func Forward(ctx iris.Context) (s.Response, error) {
	return srv.ForwardToService(ctx, Module)
}

func FindById(ctx iris.Context, id string) (data Project, err error) {
	request := s.Request{
		Header: s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")},
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/" + id,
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

func FindByIdAndToken(token, id string) (data Project, err error) {
	request := s.Request{
		Header: s.Header{Authorization: token},
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/" + id,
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

func FindOneByFilter(ctx iris.Context, filter Project) (data Project, err error) {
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

func FindMany(ctx iris.Context, filter Project, meta *h.SortPagination) (data []Project, err error) {
	req, err := filter.CreateApiRequest(iris.MethodGet, meta, "filter")
	if err != nil {
		return
	}
	res, err := srv.ProcessRequest(ctx, req)
	if err != nil {
		return
	}
	err = UnmarshalArray(&data, &res)
	return
}

func (data *Project) Insert(ctx iris.Context) (err error) {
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

func Update(ctx iris.Context, ID string, input Project) (data Project, err error) {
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

func (data Project) GenerateDefaultCategories() (s.Response, error) {
	module := "categories"
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/generate",
		Method: "POST",
		Body: m.BsonMap{
			"projectId":    fmt.Sprint(data.ID),
			"industryType": strings.ToLower(strings.ReplaceAll(data.IndustryType, " ", "_")),
			"createdBy":    data.CreatedBy,
		},
	}

	return request.Consume()
}

func GetAddress(projectId, token string) (*a.PartialAddress, error) {
	res, err := a.FindOneByReferenceId(projectId, token, "project")
	if err != nil {
		return nil, err
	}
	addr := a.PartialAddress{}
	err = addr.UnmarshalResponse(&res)
	if err != nil {
		return nil, err
	}
	if addr.Country == nil {
		addr.Country = &a.Country{}
	}
	if addr.Region == nil {
		addr.Region = &a.Region{}
	}
	if addr.Province == nil {
		addr.Province = &a.Province{}
	}
	if addr.City == nil {
		addr.City = &a.City{}
	}
	if addr.Barangay == nil {
		addr.Barangay = &a.Barangay{}
	}

	return &addr, nil
}

func (data Project) GetAddressString() string {
	address := data.ClientAddress
	loc := ""
	if address != nil {
		temp := []string{
			address.AddressLine1,
			address.AddressLine2,
		}
		barangay := address.Barangay
		if barangay != nil {
			temp = append(temp, barangay.Description)
		}
		city := address.City
		if city != nil {
			temp = append(temp, city.CityMunicipalityDescription)
		}
		province := address.Province
		if city != nil {
			temp = append(temp, province.ProvinceDescription)
		}
		country := address.Country
		if city != nil {
			temp = append(temp, country.Name)
		}

		// remove empty strings
		arr := []string{}
		for _, a := range temp {
			if a != "" {
				arr = append(arr, a)
			}
		}
		loc = strings.TrimSpace(strings.Join(arr, ", ")) + " " + address.ZipCode
	}

	return loc
}
