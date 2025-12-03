package card_transaction

import (
	"encoding/json"
	"strings"
	"time"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"

	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
	o "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/order"
	r "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/refundable"
	u "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/user"
)

const module = "card-transactions"

var Payment, Refund = 1, 2
var Pending, Credited, Refunded, PendingRefunded = 3, 1, 2, 4

var ProcessedStatus = map[int]bool{
	Refunded: true,
	Credited: true,
}

type CardTransaction struct {
	ID              interface{}     `json:"_id,omitempty"`
	ProjectId       string          `json:"projectId,omitempty" validate:"required"`
	BranchId        string          `json:"branchId,omitempty" validate:"required"`
	ReferenceNumber string          `json:"referenceNumber,omitempty"`
	TransactionType *int            `json:"transactionType,omitempty"`
	Status          *int            `json:"status,omitempty"`
	Details         *o.TerminalData `json:"details,omitempty" validate:"required"`
	CreatedAt       *time.Time      `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt       *time.Time      `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`

	// for saving
	Data    string `json:"data,omitempty"`
	OrderId string `json:"orderId,omitempty"`

	// for search
	TransactionDate string `json:"transactionDate,omitempty"`
}

func Set(user u.Payload) CardTransaction {
	bIds := user.GetBranchesStringArray()
	data := CardTransaction{
		ProjectId: user.ProjectId,
	}
	if len(bIds) > 0 {
		data.BranchId = bIds[0]
	}

	return data
}

func (data CardTransaction) GetStatusString() string {
	status := *data.Status
	s := "Unprocessed"
	switch status {
	case PendingRefunded, Refunded:
		s = "Refunded"
	case Credited:
		s = "Credited"
	}

	return s
}

func UnmarshalResponse(response s.Response) (data CardTransaction, err error) {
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

func UnmarshalMany(response s.Response) (data []CardTransaction, err error) {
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

func SetSearchPayload(search string, filter CardTransaction) m.BsonMap {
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
				{"details.cardNumber": searchRegex},
				{"details.source": searchRegex},
				{"details.cardType": searchRegex},
			},
		}
	}

	searchFilters := m.BsonMap{
		"$and": []m.BsonMap{
			searchCondition,
			structFilters,
			startDateFilter,
			endDateFilter,
			{"status": m.BsonMap{"$in": []int{Pending, PendingRefunded}}}, // return only pending and pending refunded
		},
	}

	return searchFilters
}

func Raw(filter, projection m.BsonMap, pagination *h.SortPagination) (s.Response, error) {
	proj := m.BsonMap{
		"_id":             1,
		"status":          1,
		"referenceNumber": 1,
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

func FindOne(filter, projection m.BsonMap) (data CardTransaction, statusCode int, err error) {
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

func FindMany(filter, projection m.BsonMap, pagination *h.SortPagination) (data []CardTransaction, statusCode int, err error) {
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

func List(filter, projection m.BsonMap, pagination *h.SortPagination) (data []CardTransaction, statusCode int, err error) {
	return FindMany(filter, projection, pagination)
}

func DeleteMany(ids []string) (statusCode int, err error) {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/bulk",
		Method: "DELETE",
		Body: m.MultipleId{
			ID: ids,
		},
	}

	response, err := request.Consume()

	return response.StatusCode, err
}

func (data *CardTransaction) Insert() (err error) {
	// set values if from string
	if data.Data != "" {
		terminalData := o.GetTerminalData(data.Data)
		data.Details = terminalData
		data.ReferenceNumber = terminalData.TransactionNumber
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

func (data CardTransaction) Update() { // for updating metadata also
	(s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/" + data.ID.(string),
		Method: "PUT",
		Body:   data,
	}).Consume()
}

func SetAsCredited(ids []string) { // for updating metadata also
	(s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/bulk",
		Method: "PUT",
		Body: m.UpdateOneManyData{
			Data: m.BsonMap{
				"_status": Credited,
				"_id":     ids,
			},
			SetString:   "SET `status` = $_status, updatedAt = $updatedAt",
			WhereString: "WHERE META().id in $_id",
		},
	}).Consume()
}

func GetMap(cardTxnIds []string, splitPayment []o.Payment) ([]string, map[string]*CardTransaction) {
	// collate all card transaction ids first
	for _, sp := range splitPayment {
		card := sp.Card
		if card != "" {
			cardTxnIds = append(cardTxnIds, card)
		}
	}

	tidslen := len(cardTxnIds)
	cardTxnMap := map[string]*CardTransaction{}
	if tidslen > 0 {
		temp, _, _ := FindMany(
			m.BsonMap{
				"_id": cardTxnIds,
			}, m.BsonMap{
				"_id":             1,
				"transactionType": 1,
				"status":          1,
				"details":         1,
			}, &h.SortPagination{
				Limit: tidslen,
			})
		// remap data
		for i := range temp {
			cardTxnMap[temp[i].ID.(string)] = &temp[i]
		}
	}

	return cardTxnIds, cardTxnMap
}

func (data CardTransaction) UpdateOrder(orderId, parentId string) { // for updating metadata also
	// get order
	order, _, _ := o.FindOne(
		m.BsonMap{"_id": orderId},
		m.BsonMap{"parentId": 1, "metadata": 1, "status": 1},
	)

	metadata := order.Metadata
	if o.ForRefund[order.Status] && metadata != nil {
		splitPayment := metadata.SplitPayment
		if len(splitPayment) > 0 {
			terminalData := data.Details
			terminalData.ID = data.ID.(string) // save id for refund

			// append the card refund data
			splitPayment = append(splitPayment, o.Payment{
				CardRefund: o.GetSimpleData(*terminalData),
			})

			// update order meatdata
			metadata.SplitPayment = splitPayment
			(o.Order{
				ID:       orderId,
				Metadata: metadata,
			}).Update()

			// update refundables
			amount := o.StringToFloat(terminalData.TransactionAmount)
			transaction := map[string]float64{
				parentId: amount,
			}
			opid := order.ParentId
			if opid != "" {
				orderId = opid // update refundanble amounts of paretn instead
			}
			r.UpdateAmounts(orderId, transaction, amount) // reduce amount from refundable card transaction only
		}
	}
}
