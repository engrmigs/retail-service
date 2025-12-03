package branch

import (
	"encoding/json"
	"sync"
	"time"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"

	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"

	a "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/address"
	c "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/contact"
)

const Module = "branches"

type BranchPointOfContact struct {
	Email    string             `json:"email,omitempty"`
	Contacts []c.PartialContact `json:"contacts,omitempty"`
}

type DaySchedule struct {
	Day  string `json:"day" example:"Monday"`
	From string `json:"from" example:"10:00"`
	To   string `json:"to" example:"21:00"`
}

type Branch struct {
	ID             interface{}        `json:"_id,omitempty"`
	ProjectId      string             `json:"projectId,omitempty" url:"projectId,omitempty" example:"65cc60a08c9fce770911f971"`
	Name           string             `json:"name,omitempty" url:"name,omitempty" example:"BGC Branch" validate:"required"`
	Status         string             `json:"status,omitempty" url:"status,omitempty" example:"active" validate:"required"`
	Description    string             `json:"description,omitempty" url:"description,omitempty" example:"Branch in BGC"`
	Code           *int               `json:"code,omitempty" url:"description,omitempty" example:"123"`
	StoreCode      string             `json:"storeCode,omitempty" url:"description,omitempty" example:"ABCD"`
	BranchEmail    string             `json:"branchEmail,omitempty" url:"description,omitempty" example:"branch@email.com"`
	PointOfContact interface{}        `json:"pointOfContact,omitempty" url:"pointOfContact,omitempty"`
	Latitude       *float64           `json:"lat,omitempty"`
	Longitude      *float64           `json:"long,omitempty"`
	DaysOpen       []DaySchedule      `json:"daysOpen,omitempty"`
	DeliveryHours  []DaySchedule      `json:"deliveryHours,omitempty"`
	IsDefault      *bool              `json:"isDefault,omitempty"`
	AllDay         *bool              `json:"allDay,omitempty"`
	Address        *a.PartialAddress  `json:"address,omitempty"`
	Contacts       []c.PartialContact `json:"contacts,omitempty"`
	CreatedBy      string             `json:"createdBy,omitempty" url:"createdBy"`
	CreatedAt      *time.Time         `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedBy      string             `json:"updatedBy,omitempty" url:"updatedBy"`
	UpdatedAt      *time.Time         `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`

	// zatca
	TIN string `json:"tin,omitempty" url:"tin,omitempty" example:"1010001000"`
}

func UnmarshalArray(data *[]Branch, response s.Response) error {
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

func UnmarshalResponse(response s.Response) (data Branch, err error) {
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

func UnmarshalMany(resp s.Response) (data []Branch, err error) {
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

func Raw(filter, projection m.BsonMap, pagination *h.SortPagination, token string) (s.Response, error) {
	proj := m.BsonMap{
		"_id":  1,
		"name": 1,
	}
	if len(projection) > 0 {
		proj = projection
	}
	request := s.Request{
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/raw",
		Method: "POST",
		Header: s.Header{Authorization: token},
		Body: m.RawData{
			Data:       filter,
			Projection: &proj,
			Meta:       pagination,
		},
	}

	return request.Consume()
}

func FindOne(filter, projection m.BsonMap, token string) (data Branch, statusCode int, err error) {
	response, err := Raw(filter, projection, nil, token)
	if err != nil {
		return data, statusCode, err
	}

	statusCode = response.StatusCode
	if statusCode == 200 {
		data, err = UnmarshalResponse(response)
	}

	return data, statusCode, err
}

func FindMany(filter, projection m.BsonMap, pagination *h.SortPagination, token string) (data []Branch, statusCode int, err error) {
	response, err := Raw(filter, projection, pagination, token)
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

func FindById(ID, token string) (data Branch, statusCode int, err error) {
	request := s.Request{
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/" + ID,
		Method: "GET",
		Header: s.Header{Authorization: token},
	}

	response, err := request.Consume()
	if err != nil {
		return data, statusCode, err
	}

	statusCode = response.StatusCode
	if statusCode == 200 {
		data, err = UnmarshalResponse(response)
	}

	return data, statusCode, err
}

func FindByIds(ids []string, token string, projection ...m.BsonMap) (data []Branch, statusCode int, err error) {
	project := m.BsonMap{}
	if projection != nil {
		project = projection[0]
	}
	request := s.Request{
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/find-by-ids",
		Method: "POST",
		Header: s.Header{Authorization: token},
		Body: m.MultipleId{
			ID:         ids,
			Projection: &project,
			Meta: &h.SortPagination{
				Limit: len(ids),
			},
		},
	}

	response, err := request.Consume()
	if err != nil {
		return data, statusCode, err
	}

	statusCode = response.StatusCode
	if statusCode == 200 {
		data, err = UnmarshalMany(response)
	}

	return data, statusCode, err
}

func List(filter, projection m.BsonMap, pagination *h.SortPagination, token string) (data []Branch, statusCode int, err error) {
	return FindMany(filter, projection, pagination, token)
}

func (branch *Branch) AttachBranchLinkedData(token string) {
	branchId := (*branch).ID.(string)

	var wg sync.WaitGroup
	var mutex sync.Mutex

	// get address
	wg.Add(1)
	go func(wg *sync.WaitGroup) {
		defer wg.Done()

		mutex.Lock()
		branch.Address, _ = getBranchAddress(branchId, token)
		mutex.Unlock()
	}(&wg)

	// get contacts
	wg.Add(1)
	go func(wg *sync.WaitGroup) {
		defer wg.Done()

		mutex.Lock()
		branch.Contacts, _ = getBranchContacts(branchId, token)
		mutex.Unlock()
	}(&wg)

	wg.Wait()
}

func getBranchAddress(branchId, token string) (*a.PartialAddress, error) {
	res, err := a.FindOneByReferenceId(branchId, token, "branch")
	if err != nil {
		return nil, err
	}
	bAddr := a.PartialAddress{}
	err = bAddr.UnmarshalResponse(&res)
	if err != nil {
		return nil, err
	}
	if bAddr.Country == nil {
		bAddr.Country = &a.Country{}
	}
	if bAddr.Region == nil {
		bAddr.Region = &a.Region{}
	}
	if bAddr.Province == nil {
		bAddr.Province = &a.Province{}
	}
	if bAddr.City == nil {
		bAddr.City = &a.City{}
	}
	if bAddr.Barangay == nil {
		bAddr.Barangay = &a.Barangay{}
	}

	return &bAddr, nil
}

func getBranchContacts(branchId, token string) ([]c.PartialContact, error) {
	res, err := c.FindByReferenceId(branchId, token)
	if err != nil {
		return []c.PartialContact{}, err
	}
	contacts := []c.PartialContact{}
	err = c.UnmarshalPartialContactsArray(&contacts, &res)
	if err != nil {
		return []c.PartialContact{}, err
	}
	return contacts, nil
}
