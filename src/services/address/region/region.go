package region

import (
	"encoding/json"

	"github.com/kataras/iris/v12"
	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"
	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
)

const (
	Module    = "addresses"
	SubModule = "regions"
)

type Region struct {
	ID                interface{} `json:"_id,omitempty" url:"_id"`
	PsgcCode          string      `json:"psgcCode,omitempty" url:"psgcCode,omitempty"`
	AreaCode          string      `json:"areaCode,omitempty" url:"areaCode,omitempty"`
	RegionCode        string      `json:"regionCode,omitempty" url:"regionCode,omitempty"`
	RegionDescription string      `json:"regionDescription,omitempty" url:"regionDescription,omitempty"`
}

func (s *Region) UnmarshalResponse(response *s.Response) error {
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

func UnmarshalArray(arr *[]Region, response *s.Response) error {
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

func FindById(ctx iris.Context, ID string) (data Region, err error) {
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

func FindByIds(ctx iris.Context, ids []string) (data []Region, err error) {
	request := s.Request{
		Header: s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")},
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/" + SubModule + "/find-by-ids",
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
