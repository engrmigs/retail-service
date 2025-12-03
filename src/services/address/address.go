package address

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/kataras/iris/v12"
	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"
	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
)

const (
	Module = "addresses"
)

type PartialAddress struct {
	CountryCode  string `json:"countryCode,omitempty" url:"countryCode,omitempty" example:"PH" validate:"required"`
	RegionCode   string `json:"regionCode,omitempty" url:"regionCode,omitempty" example:""`
	ProvinceCode string `json:"provinceCode,omitempty" url:"provinceCode,omitempty" example:""`
	CityCode     string `json:"cityCode,omitempty" url:"cityCode,omitempty" example:""`
	BarangayCode string `json:"barangayCode,omitempty" url:"barangayCode,omitempty" example:""`
	AddressLine1 string `json:"addressLine1,omitempty" url:"addressLine1,omitempty" validate:"required"`
	AddressLine2 string `json:"addressLine2,omitempty" url:"addressLine2,omitempty"`
	ZipCode      string `json:"zipCode,omitempty" url:"addressLine2,omitempty" validate:"required"`
	// extended info
	Country  *Country  `json:"country,omitempty"`
	Region   *Region   `json:"region,omitempty"`
	Province *Province `json:"province,omitempty"`
	City     *City     `json:"city,omitempty"`
	Barangay *Barangay `json:"barangay,omitempty"`

	// zatca
	StreetName          string `json:"streetName,omitempty"`
	BuildingNumber      string `json:"buildingNumber,omitempty"`
	CitySubdivisionName string `json:"citySubdivisionName,omitempty"`
}

type Country struct {
	Code string `json:"code,omitempty" url:"code,omitempty"`
	Name string `json:"name,omitempty" url:"name,omitempty"`
}

type Region struct {
	PsgcCode          string `json:"psgcCode,omitempty" url:"psgcCode,omitempty"`
	AreaCode          string `json:"areaCode,omitempty" url:"areaCode,omitempty"`
	RegionCode        string `json:"regionCode,omitempty" url:"regionCode,omitempty"`
	RegionDescription string `json:"regionDescription,omitempty" url:"regionDescription,omitempty"`
}

type Province struct {
	PsgcCode            string `json:"psgcCode,omitempty" url:"psgcCode,omitempty"`
	RegionCode          string `json:"regionCode,omitempty" url:"regionCode,omitempty"`
	ProvinceCode        string `json:"provinceCode,omitempty" url:"provinceCode,omitempty"`
	ProvinceDescription string `json:"provinceDescription,omitempty" url:"provinceDescription,omitempty"`
}

type City struct {
	PsgcCode                    string `json:"psgcCode,omitempty" url:"psgcCode,omitempty"`
	RegionCode                  string `json:"regionCode,omitempty" url:"regionCode,omitempty"`
	ProvinceCode                string `json:"provinceCode,omitempty" url:"provinceCode,omitempty"`
	CityMunicipalityCode        string `json:"cityMunicipalityCode,omitempty" url:"cityMunicipalityCode,omitempty"`
	CityMunicipalityDescription string `json:"cityMunicipalityDescription,omitempty" url:"cityMunicipalityDescription,omitempty"`
}

type Barangay struct {
	ID                   interface{} `json:"_id,omitempty" url:"_id"`
	Code                 string      `json:"code,omitempty" url:"code,omitempty"`
	Description          string      `json:"description,omitempty" url:"description,omitempty"`
	RegionCode           string      `json:"regionCode,omitempty" url:"regionCode,omitempty"`
	ProvinceCode         string      `json:"provinceCode,omitempty" url:"provinceCode,omitempty"`
	CityMunicipalityCode string      `json:"cityMunicipalityCode,omitempty" url:"cityMunicipalityCode,omitempty"`
}

type Address struct {
	ID           interface{} `json:"_id,omitempty" url:"_id"`
	Model        string      `json:"model,omitempty" url:"model" example:"branch" validate:"required"`
	ReferenceId  string      `json:"referenceId,omitempty" url:"referenceId" example:"65cc60a08c9fce770911f972" validate:"required"`
	CountryCode  string      `json:"countryCode,omitempty" url:"countryCode,omitempty" example:"PH" validate:"required"`
	RegionCode   string      `json:"regionCode,omitempty" url:"regionCode,omitempty" example:""`
	ProvinceCode string      `json:"provinceCode,omitempty" url:"provinceCode,omitempty" example:""`
	CityCode     string      `json:"cityCode,omitempty" url:"cityCode,omitempty" example:""`
	BarangayCode string      `json:"barangayCode,omitempty" url:"barangayCode,omitempty" example:""`
	AddressLine1 string      `json:"addressLine1,omitempty" url:"addressLine1,omitempty" validate:"required"`
	AddressLine2 string      `json:"addressLine2,omitempty" url:"addressLine2,omitempty"`
	ZipCode      string      `json:"zipCode,omitempty" url:"addressLine2,omitempty" validate:"required"`
	CreatedAt    *time.Time  `json:"createdAt,omitempty" url:"-"`
	UpdatedAt    *time.Time  `json:"updatedAt,omitempty" url:"-"`
}

func (s *PartialAddress) UnmarshalResponse(response *s.Response) error {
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

func (ba *PartialAddress) ToAddress() (addr Address, err error) {
	bytes, err := json.Marshal(ba)
	if err != nil {
		return
	}
	err = json.Unmarshal(bytes, &addr)
	if err != nil {
		return
	}
	return
}

func (s *Address) UnmarshalResponse(response *s.Response) error {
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

func UnmarshalArray(arr *[]Address, response *s.Response) error {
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

func FindOneByReferenceId(id, token, model string) (s.Response, error) {
	request := s.Request{
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/filter/extended?model=" + model + "&referenceId=" + id,
		Method: "GET",
	}
	request.Header = s.Header{Authorization: token}

	return request.Consume()
}

func FindByIds(ctx iris.Context, ids []string) (response s.Response, err error) {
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

	return request.Consume()
}

func GetIdsByReferenceId(ctx iris.Context, id string) (ids []string, err error) {
	request := s.Request{
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/raw",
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
	data := []Address{}
	err = json.Unmarshal(bytes, &data)
	for _, c := range data {
		ids = append(ids, c.ID.(string))
	}
	return
}

func (a *Address) Insert(ctx iris.Context, model, refId string) (s.Response, error) {
	b := h.StructToMap(a, "json", false)
	b["model"] = model
	b["referenceId"] = refId
	request := s.Request{
		Uri:    cfg.Services[Module] + "/api/v1/" + Module,
		Method: "POST",
		Body:   b,
	}
	request.Header = s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")}

	return request.Consume()
}

func (a *Address) Update(ctx iris.Context) (s.Response, error) {
	b := h.StructToMap(a, "json", false)
	delete(b, "_id")
	delete(b, "model")
	delete(b, "referenceId")
	request := s.Request{
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/" + a.ID.(string),
		Method: "PUT",
		Body:   b,
	}
	request.Header = s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")}

	return request.Consume()
}

func DeleteByReferenceId(ctx iris.Context, refId string) error {
	ids, err := GetIdsByReferenceId(ctx, refId)
	if err != nil {
		return err
	}

	request := s.Request{
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/bulk",
		Method: "DELETE",
		Body: m.MultipleId{
			ID: ids,
		},
	}
	request.Header = s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")}
	_, err = request.Consume()
	return err
}

func (data PartialAddress) GetLocationString() string {
	temp := []string{
		data.AddressLine1,
		data.AddressLine2,
		data.Barangay.Description,
		data.City.CityMunicipalityDescription,
		data.Province.ProvinceDescription,
		data.Country.Name,
	}

	// remove empty strings
	arr := []string{}
	for _, a := range temp {
		if a != "" {
			arr = append(arr, a)
		}
	}
	return strings.TrimSpace(strings.Join(arr, ", ")) + " " + data.ZipCode
}
