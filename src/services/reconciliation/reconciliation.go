package reconciliation

import (
	"encoding/json"
	"strings"
	"time"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"

	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
	o "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/order"
	u "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/user"
)

const module = "reconciliations"

type Reconciliation struct {
	ID              interface{}     `json:"_id,omitempty"`
	ProjectId       string          `json:"projectId,omitempty" url:"projectId" validate:"required"`
	BranchId        string          `json:"branchId,omitempty" url:"branchId" validate:"required"`
	ReferenceNumber string          `json:"referenceNumber,omitempty" url:"referenceNumber" validate:"required"`
	Status          string          `json:"status,omitempty" url:"status" validate:"required"`
	RequestedBy     string          `json:"requestedBy,omitempty" url:"requestedBy"`
	Details         *o.TerminalData `json:"details,omitempty" url:"details"`
	CreatedAt       *time.Time      `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt       *time.Time      `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`

	// for search
	TransactionDate string `json:"transactionDate,omitempty"`

	// for saving
	Data string `json:"data,omitempty"`

	// for listing
	Stan       string `json:"stan,omitempty"`
	TerminalId string `json:"terminalId,omitempty"`
}

func UnmarshalResponse(response s.Response) (data Reconciliation, err error) {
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

func UnmarshalMany(resp s.Response) (data []Reconciliation, err error) {
	bytes, err := json.Marshal(resp.Data)
	if err != nil {
		return data, err
	}
	err = json.Unmarshal(bytes, &data)
	if err != nil {
		return data, err
	}
	return data, nil
}

func SetSearchPayload(search string, filter Reconciliation) m.BsonMap {
	searchRegex := m.BsonMap{"$regex": search, "$options": "si"}

	structFilters := h.StructToMap(filter, "json", true)
	startDateFilter := m.BsonMap{}
	endDateFilter := m.BsonMap{}
	searchCondition := m.BsonMap{}

	transactionDates := strings.Split(filter.TransactionDate, "|")
	if len(transactionDates) > 1 {
		// parse dates
		startDateFilter["createdAt"] = m.BsonMap{"$gte": transactionDates[0] + "T00:00:00Z"}
		endDateFilter["createdAt"] = m.BsonMap{"$lte": transactionDates[1] + "T23:59:59Z"}

		// remove transactionDate in structFilters
		delete(structFilters, "transactionDate")
	}

	if search != "" {
		searchCondition = m.BsonMap{
			"$or": []m.BsonMap{
				{"referenceNumber": searchRegex},
			},
		}
	}

	searchFilters := m.BsonMap{
		"$and": []m.BsonMap{
			searchCondition,
			structFilters,
			startDateFilter,
			endDateFilter,
			{"status": []string{"ACTIVE", "INACTIVE"}}, // return only pending and pending refunded
		},
	}

	return searchFilters
}

func Set(user u.Payload) Reconciliation {
	bIds := user.GetBranchesStringArray()
	data := Reconciliation{
		ProjectId: user.ProjectId,
	}
	if len(bIds) > 0 {
		data.BranchId = bIds[0]
	}

	data.RequestedBy = user.FirstName + " " + user.LastName

	return data
}

func Raw(filter, projection m.BsonMap, pagination *h.SortPagination) (s.Response, error) {
	proj := m.BsonMap{
		"_id":             1,
		"referenceNumber": 1,
		"status":          1,
		"requestedBy":     1,
		"details":         1,
	}
	if len(projection) > 0 {
		proj = projection
	}
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/raw",
		Method: "POST",
		Body: m.RawData{
			Data:       filter,
			Projection: &proj,
			Meta:       pagination,
		},
	}

	return request.Consume()
}

func FindOne(filter, projection m.BsonMap) (data Reconciliation, statusCode int, err error) {
	response, err := Raw(filter, projection, nil)
	if err != nil {
		return data, statusCode, err
	}

	statusCode = response.StatusCode
	if statusCode == 200 {
		data, err = UnmarshalResponse(response)
	}

	return data, statusCode, err
}

func FindMany(filter, projection m.BsonMap, pagination *h.SortPagination) (data []Reconciliation, statusCode int, err error) {
	response, err := Raw(filter, projection, pagination)
	if err != nil {
		return data, statusCode, err
	}

	statusCode = response.StatusCode
	if statusCode == 200 {
		data, err = UnmarshalMany(response)
	}

	meta := response.Meta
	if meta != nil {
		*pagination = *meta
	}

	return data, statusCode, err
}

func List(filter, projection m.BsonMap, pagination *h.SortPagination) (data []Reconciliation, statusCode int, err error) {
	return FindMany(filter, projection, pagination)
}

func (data *Reconciliation) Insert() (err error) {
	// set values if from string
	if data.Data != "" {
		terminalData := o.GetTerminalData(data.Data)
		data.Details = terminalData
		refNum := terminalData.Stan
		if refNum == "" {
			refNum = o.GenerateTrackingNumber("REC-")
		}
		data.ReferenceNumber = refNum
		data.Status = "ACTIVE"
	}
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module,
		Method: "POST",
		Body:   *data,
	}
	res, err := request.Consume()
	if err != nil {
		return err
	}

	*data, err = UnmarshalResponse(res)

	return err
}
