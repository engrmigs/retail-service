package media

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"
	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"

	mu "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/media_usage"
)

const (
	module = "media"
)

type Media struct {
	ID          interface{} `json:"_id,omitempty" url:"_id"`
	Filename    string      `json:"filename,omitempty" url:"filename" form:"filename" search:"true"`
	Size        float64     `json:"size,omitempty" url:"size" form:"size"`
	Url         string      `json:"url,omitempty" url:"url" form:"url"`
	FeaturedUrl string      `json:"featuredUrl,omitempty" url:"featuredUrl" form:"featuredUrl"`
	ThumbUrl    string      `json:"thumbUrl,omitempty" url:"thumbUrl" form:"thumbUrl"`
	AltText     string      `json:"altText,omitempty" url:"altText" form:"altText"`
	Caption     string      `json:"caption,omitempty" url:"caption" form:"caption"`
	Width       float64     `json:"width,omitempty" url:"width" form:"width"`
	Height      float64     `json:"height,omitempty" url:"height" form:"height"`
	Type        string      `json:"type,omitempty" url:"type" form:"type"`
	Status      string      `json:"status,omitempty" url:"status" form:"status"`
	User        string      `json:"user,omitempty" url:"user" form:"user"`
	ProjectId   string      `json:"projectId,omitempty" url:"projectId" form:"projectId"`
	Branches    []string    `json:"branches,omitempty" url:"branches" form:"branches"`
	CreatedAt   *time.Time  `json:"createdAt,omitempty" url:"-"`
	UpdatedAt   *time.Time  `json:"updatedAt,omitempty" url:"-"`

	// for listing
	Search      string `json:"-" url:"search"`
	ProjectName string `json:"projectName,omitempty"`

	// for extended return
	MediaUsages []mu.MediaUsage `json:"mediaUsages,omitempty" url:"-" form:"mediaUsages"`
}

func (data *Media) UnmarshalResponse(response *s.Response) error {
	bytes, err := json.Marshal(response.Data)
	if err != nil {
		return err
	}
	err = json.Unmarshal(bytes, &data)
	if err != nil {
		return err
	}
	return nil
}

func UnmarshalArray(arr *[]Media, response *s.Response) error {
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

func UnmarshalResponse(response s.Response) (data Media, err error) {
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

func UnmarshalMany(resp s.Response) (mds []Media, err error) {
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

func FindByIds(ids []string, projection m.BsonMap) (response s.Response, err error) {
	bm := &m.BsonMap{
		"_id":         1,
		"url":         1,
		"featuredUrl": 1,
		"thumbUrl":    1,
	}
	if projection != nil {
		bm = &projection
	}
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/find-by-ids",
		Method: "POST",
		Body: m.MultipleId{
			ID:         ids,
			Projection: bm,
			Meta: &h.SortPagination{
				Limit: len(ids),
			},
		},
	}

	return request.Consume()
}

func FindById(ID string) (response s.Response, err error) {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/raw",
		Method: "POST",
		Body: m.RawData{
			Data: m.BsonMap{
				"_id": ID,
			},
			Projection: &m.BsonMap{
				"user":      0,
				"createdAt": 0,
				"updatedAt": 0,
			},
		},
	}

	return request.Consume()
}

func GetByIds(ids []string, projection m.BsonMap) (map[string]Media, error) {
	data := map[string]Media{}
	// remove empty values
	clearedIds := []string{}
	for i := range ids {
		if ids[i] != "" {
			clearedIds = append(clearedIds, ids[i])
		}
	}
	response, err := FindByIds(clearedIds, projection)
	if err != nil || response.StatusCode != 200 {
		return data, err
	}

	mds, err := UnmarshalMany(response)
	if err != nil {
		return data, err
	}

	// return data[id] = media
	for _, md := range mds {
		ID := fmt.Sprint(md.ID)
		md.ID = nil // remove ID
		data[ID] = md
	}

	return data, err
}

func GenerateQRCode(data interface{}) (media Media, err error) {
	mod := "generate"
	request := s.Request{
		Uri:    cfg.Services[mod] + "/api/v1/" + mod + "/qr",
		Method: "POST",
		Body:   data,
	}

	response, err := request.Consume()
	if err != nil {
		return media, err
	}

	if response.StatusCode != 200 {
		err = errors.New(response.Message)
		return media, err
	}

	err = h.Copy(response.Data, &media)

	return
}
