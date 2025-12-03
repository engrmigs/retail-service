package project

import (
	"encoding/json"
	"time"

	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"

	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
)

type Transition struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type Workflow struct {
	ID                     interface{}             `json:"_id,omitempty" url:"_id"`
	ProjectId              string                  `json:"projectId,omitempty" url:"projectId" validate:"required"`
	Name                   string                  `json:"name,omitempty" url:"name" validate:"required"`
	Process                string                  `json:"process,omitempty" url:"process" validate:"required"`
	States                 []string                `json:"states,omitempty"`
	Transitions            map[string][]string     `json:"transitions,omitempty"`
	TransitionEvents       map[string][]Transition `json:"transitionEvents,omitempty"`
	AdminTranslations      map[string]string       `json:"adminTranslations,omitempty"`
	StorefrontTranslations map[string]string       `json:"storefrontTranslations,omitempty"`
	CreatedAt              *time.Time              `json:"createdAt,omitempty" url:"-"`
	UpdatedAt              *time.Time              `json:"updatedAt,omitempty" url:"-"`
}

func (data *Workflow) UnmarshalResponse(response s.Response) error {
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

func GetProjectWorkflow(projectId, token string, process ...string) *Workflow {
	workflow := "order-admin"
	if len(process) > 0 && process[0] != "" {
		workflow = process[0]
	}
	request := s.Request{
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/" + projectId + "/workflows/" + workflow,
		Header: s.Header{Authorization: token},
		Method: "GET",
	}

	response, err := request.Consume()
	if err != nil {
		return nil
	}

	data := Workflow{}
	err = data.UnmarshalResponse(response)
	if err != nil {
		return nil
	}

	return &data
}

func DeleteProjectWorkflow(projectId, process, token string) *Workflow {
	request := s.Request{
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/" + projectId + "/workflows/" + process,
		Header: s.Header{Authorization: token},
		Method: "DELETE",
	}

	response, err := request.Consume()
	if err != nil {
		return nil
	}

	data := Workflow{}
	err = data.UnmarshalResponse(response)
	if err != nil {
		return nil
	}

	return &data
}
