package kitchen_order

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"

	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
	c "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/cart"
	cust "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/customer"
	mn "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/menu"
	u "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/user"
)

const module = "kitchen-orders"

var DefaultProjection = m.BsonMap{
	"_id":           1,
	"displayStatus": 1,
	"customerId":    1,
	// "items":          1,
	"createdAt": 1,
}

type Item struct {
	ID              interface{} `json:"_id,omitempty"`
	Name            string      `json:"name,omitempty"`
	PreparationTime float64     `json:"preparationTime,omitempty"`
	LapsedTime      float64     `json:"lapsedTime,omitempty"`
	DelayedTime     float64     `json:"delayedTime,omitempty"`
	StartTime       *time.Time  `json:"startTime,omitempty"`
	Sku             string      `json:"sku,omitempty"`
	Quantity        int         `json:"quantity,omitempty"`
	Price           float64     `json:"price,omitempty"`
	TotalPrice      float64     `json:"totalPrice,omitempty"`
	SumPrice        float64     `json:"sumPrice,omitempty"`
	Status          string      `json:"status,omitempty"`
	DisplayStatus   string      `json:"displayStatus,omitempty"`
	Recipes         []mn.Recipe `json:"recipes,omitempty"`
	RelatedRecipes  []mn.Recipe `json:"relatedRecipes,omitempty"`
}

type KitchenOrder struct {
	ID            interface{} `json:"_id,omitempty"`
	ProjectId     string      `json:"projectId,omitempty" validate:"required"`
	BranchId      string      `json:"branchId,omitempty" validate:"required"`
	Status        string      `json:"status,omitempty" validate:"required"`
	DisplayStatus string      `json:"displayStatus,omitempty" validate:"required"`
	OrderId       string      `json:"orderId,omitempty" validate:"required"`
	OrderTypeId   string      `json:"orderTypeId,omitempty" validate:"required"`
	TableId       string      `json:"tableId,omitempty"`
	WaiterId      string      `json:"waiterId,omitempty"`
	CustomerId    string      `json:"customerId,omitempty"`
	Items         []Item      `json:"items,omitempty" validate:"required"`
	Workflow      string      `json:"workflow,omitempty" validate:"required"`
	StartTime     *time.Time  `json:"startTime,omitempty"`
	OrderServedAt *time.Time  `json:"orderServedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	CreatedAt     *time.Time  `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt     *time.Time  `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`

	// for search
	TransactionDate string `json:"transactionDate,omitempty"`

	// for saving
	Data string `json:"data,omitempty"`

	// linked data
	OrderType      *Item         `json:"orderType,omitempty"`
	Table          *Item         `json:"table,omitempty"`
	Waiter         *Item         `json:"waiter,omitempty"`
	Customer       *cust.Payload `json:"customer,omitempty"`
	TrackingNumber string        `json:"trackingNumber,omitempty" url:"trackingNumber,omitempty"`
	IsPaid         *bool         `json:"isPaid,omitempty"`

	TotalPreparationTime float64 `json:"totalPreparationTime,omitempty"`
}

type StatusMap struct {
	Count int            `json:"count,omitempty"`
	Items []KitchenOrder `json:"items,omitempty"`
}

type UpdateData struct {
	ID       interface{} `json:"_id,omitempty"`
	TableId  string      `json:"tableId,omitempty"`
	WaiterId string      `json:"waiterId,omitempty"`
	Items    []int       `json:"items,omitempty"`
}

func UnmarshalResponse(response s.Response) (data KitchenOrder, err error) {
	err = h.Copy(response.Data, &data)
	return data, err
}

func UnmarshalMany(response s.Response) (data []KitchenOrder, err error) {
	err = h.Copy(response.Data, &data)
	return data, err
}

func SetSearchPayload(search string, filter KitchenOrder, includeAllStatuses bool) m.BsonMap {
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
				{"trackingNumber": searchRegex},
			},
		}
	}

	arr := []m.BsonMap{
		searchCondition,
		structFilters,
		startDateFilter,
		endDateFilter,
	}
	if !includeAllStatuses {
		arr = append(arr, m.BsonMap{"status": m.BsonMap{"$nin": []string{"payment_received", "order_complete"}}}) // do not return payment received and order_complete
	}
	searchFilters := m.BsonMap{
		"$and": arr,
	}

	return searchFilters
}

func Set(user u.Payload) KitchenOrder {
	bIds := user.GetBranchesStringArray()
	data := KitchenOrder{
		ProjectId: user.ProjectId,
	}
	if len(bIds) > 0 {
		data.BranchId = bIds[0]
	}

	return data
}

func Raw(filter, projection m.BsonMap, pagination *h.SortPagination) (s.Response, error) {
	proj := DefaultProjection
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

func FindOne(filter, projection m.BsonMap) (data KitchenOrder, statusCode int, err error) {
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

func FindMany(filter, projection m.BsonMap, pagination *h.SortPagination) (data []KitchenOrder, statusCode int, err error) {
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

func List(filter, projection m.BsonMap, pagination *h.SortPagination) (data []KitchenOrder, statusCode int, err error) {
	return FindMany(filter, projection, pagination)
}

func ListV2(filter, projection m.BsonMap, pagination *h.SortPagination) (data []KitchenOrder, statusCode int, err error) {
	proj := DefaultProjection
	if projection != nil {
		proj = projection
	}
	arr := m.HandleProjection(&proj)
	// need to separate to not have prefix a.
	arr = append(arr, "`orderType`")
	arr = append(arr, "`table`")
	arr = append(arr, "`waiter`")
	arr = append(arr, "`trackingNumber`")
	arr = append(arr, "`isPaid`")
	where, values := m.HandleOperators(filter, 0)
	whereStmt := ""
	if len(where) > 0 {
		whereStmt = "WHERE " + strings.Join(where, " AND ")
	}
	values["paymentId"] = "new_order"
	letArray := []string{
		"`orderType` = (SELECT b.`_id`, b.`name` FROM order_types as b WHERE META(b).id = a.`orderTypeId` LIMIT 1)[0]",
		"`table` = (SELECT b.`_id`, b.`name` FROM tables as b WHERE META(b).id = a.`tableId` LIMIT 1)[0]",
		"`waiter` = (SELECT b.`_id`, b.`name` FROM waiters as b WHERE META(b).id = a.`waiterId` LIMIT 1)[0]",
		"`order` = (SELECT b.`trackingNumber`, b.`paymentId` FROM orders as b WHERE META(b).id = a.`orderId` LIMIT 1)[0]",
		"`trackingNumber` = `order`.trackingNumber",
		"`isPaid` = CASE WHEN `order`.`paymentId` = $paymentId THEN false ELSE true END", // paymentId is set to new_order when checking out unpaid orders
	}
	letStmt := "LET " + strings.Join(letArray, ", ")
	sql := strings.Join(
		[]string{
			"SELECT " + strings.Join(arr, ", "),
			"FROM `kitchen_orders` as a",
			letStmt,
			whereStmt,
		},
		" ",
	)

	cf := "META(a).id"
	if pagination != nil {
		sortMap := m.BsonMap{}
		page, limit, offset := m.GetPagination(pagination, &sortMap, nil) // get pagination
		orderBys := []string{}
		// k can only be name or price
		for k, v := range sortMap {
			if v == 1 {
				orderBys = append(orderBys, "`"+k+"` ASC")
			} else {
				orderBys = append(orderBys, "`"+k+"` DESC")
			}
		}
		sql += ` ORDER BY ` + strings.Join(orderBys, ", ") + ` LIMIT ` + fmt.Sprint(limit) + ` OFFSET ` + fmt.Sprint(offset) + `;` // append pagination

		// get totalCount first
		resp, err := c.RawQuery(
			m.QueryData{
				CountField: cf,
				Raw: strings.Join(
					[]string{
						"SELECT COUNT(" + cf + ") as `total`",
						"FROM `kitchen_orders` AS a ",
						whereStmt,
					},
					" ",
				),
				Values: values,
			},
		)

		total := 0
		if err == nil {
			temp := m.BsonMap{}
			b, _ := json.Marshal(resp.Data)
			json.Unmarshal(b, &temp)
			if t, ok := temp["total"].(float64); ok {
				total = int(t)
			}
		}

		// then udpate pagination, pagination count will be updated on caller function
		pagination.Set(page, limit, 0, total)
	}

	res, err := c.RawQuery(
		m.QueryData{
			Raw:    sql,
			Values: values,
		},
	)
	statusCode = res.StatusCode
	if err != nil {
		return
	}

	data, err = UnmarshalMany(res)
	if err != nil {
		return
	}

	if pagination != nil {
		pagination.Count = len(data)
	}

	return
}

func GetById(ID string) (data KitchenOrder, statusCode int, err error) {
	arr, statusCode, err := ListV2(m.BsonMap{"_id": ID}, m.BsonMap{
		"_id":           1,
		"status":        1,
		"displayStatus": 1,
		"items":         1,
		"workflow":      1,
		"createdAt":     1,
		"orderServedAt": 1,
		"customerId":    1,
	}, nil)
	if err != nil {
		return
	}

	if len(arr) > 0 {
		data = arr[0]
	}

	return
}

func (data *KitchenOrder) Insert() (err error) {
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

func (data *KitchenOrder) Update() (err error) {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/" + data.ID.(string),
		Method: "PUT",
		Body:   *data,
	}
	res, err := request.Consume()
	if err != nil {
		return err
	}

	*data, err = UnmarshalResponse(res)

	return err
}

func GetRecipeItems(recipes []mn.Recipe) []mn.Recipe {
	items := []mn.Recipe{}
	for _, rcp := range recipes {
		items = append(items, mn.Recipe{
			Name:       rcp.Name,
			Price:      rcp.Price,
			TotalPrice: rcp.TotalPrice,
		})
	}
	return items
}

func (data Item) GetLapsedDuration() float64 {
	startTime := data.StartTime
	if startTime != nil {
		duration := time.Since(*startTime)
		return h.GetMonetaryValue(duration.Minutes())
	}

	return 0
}

// if preparation time is set and already lapsed
func (data Item) IsAlreadyLapsed() bool {
	return data.PreparationTime != 0 && data.GetLapsedDuration() > data.PreparationTime
}

func AppendCustomers(data *[]KitchenOrder) {
	arr := *data
	// get medias
	cids := []string{}
	for _, a := range arr {
		cid := a.CustomerId
		if cid != "" {
			cids = append(cids, cid)
		}
	}
	if len(cids) > 0 {
		customers, _, err := cust.FindMany(m.BsonMap{"_id": cids}, m.BsonMap{"firstName": 1, "lastName": 1}, &h.SortPagination{Limit: len(cids)})
		if err == nil {
			// make map
			custMap := map[string]cust.Payload{}
			for _, cst := range customers {
				// just return the fullname and empty first and last
				cst.FullName = cst.FirstName + " " + cst.LastName
				cst.FirstName = ""
				cst.LastName = ""
				custMap[cst.ID] = cst
			}
			for i, a := range arr {
				cid := a.CustomerId
				if cid != "" {
					arr[i].CustomerId = ""
					cst := custMap[cid]
					if cst.ID != "" {
						arr[i].Customer = &cst
					}
				}
			}
			*data = arr
		}
	}
}
