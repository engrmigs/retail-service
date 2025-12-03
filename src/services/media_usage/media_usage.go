package media_usage

import (
	"encoding/json"
	"time"

	_ "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	_ "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"
	_ "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
)

const (
	module = "media-usages"
)

type MediaUsage struct {
	ID          interface{} `json:"_id,omitempty" url:"_id"`
	Model       string      `json:"model,omitempty" url:"model" example:"media" validate:"required"`
	ReferenceId string      `json:"referenceId,omitempty" url:"referenceId" example:"65cc60a08c9fce770911f972" validate:"required"`
	MediaId     string      `json:"mediaId,omitempty" example:"65cc60a08c9fce770911f972" validate:"required"`
	CreatedAt   *time.Time  `json:"createdAt,omitempty" url:"-"`
	UpdatedAt   *time.Time  `json:"updatedAt,omitempty" url:"-"`
}

func (data *MediaUsage) Unmarshal(response s.Response) error {
	bytes, err := json.Marshal(response.Data)
	if err != nil {
		return err
	}
	err = json.Unmarshal(bytes, data)
	if err != nil {
		return err
	}
	return nil
}

func UnmarshalArray(data *[]MediaUsage, response s.Response) error {
	bytes, err := json.Marshal(response.Data)
	if err != nil {
		return err
	}
	err = json.Unmarshal(bytes, data)
	if err != nil {
		return err
	}
	return nil
}
