package banner

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"

	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
	b "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/branch"
	md "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/media"
	u "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/user"
)

const module = "banners"

var DefaultProjection = m.BsonMap{
	"_id":            1,
	"mediaIds":       1,
	"popupDuration":  1,
	"frequency":      1,
	"adFormat":       1,
	"displayTrigger": 1,
}

type Banner struct {
	ID             interface{} `json:"_id,omitempty" url:"_id"`
	ProjectId      string      `json:"projectId,omitempty" url:"projectId"`
	Name           string      `json:"name,omitempty" url:"name"`
	Description    string      `json:"description,omitempty"`
	BranchIds      []string    `json:"branchIds,omitempty" url:"branchIds"`
	Status         string      `json:"status,omitempty" url:"status"`
	Platform       []string    `json:"platform,omitempty" url:"platform"`
	Placement      []string    `json:"placement,omitempty" url:"placement"`
	MediaIds       []string    `json:"mediaIds,omitempty"`
	AdFormat       string      `json:"adFormat,omitempty" url:"adFormat"`
	PopupDuration  *int        `json:"popupDuration,omitempty"`
	DisplayTrigger string      `json:"displayTrigger,omitempty" url:"displayTrigger"`
	TriggerValue   *int        `json:"triggerValue,omitempty"` // For percentage (0-100) or seconds
	Frequency      string      `json:"frequency,omitempty" url:"frequency"`
	StartDate      *time.Time  `json:"startDate,omitempty"`
	EndDate        *time.Time  `json:"endDate,omitempty"`
	CreatedBy      string      `json:"createdBy,omitempty"`
	CreatedAt      *time.Time  `json:"createdAt,omitempty"`
	UpdatedBy      string      `json:"updatedBy,omitempty"`
	UpdatedAt      *time.Time  `json:"updatedAt,omitempty"`

	Media    []md.Media `json:"media,omitempty" url:"-"`
	Branches []b.Branch `json:"branches,omitempty" url:"-"`
}

func UnmarshalResponse(response s.Response) (data Banner, err error) {
	err = h.Copy(response.Data, &data)
	return data, err
}

func UnmarshalMany(response s.Response) (data []Banner, err error) {
	err = h.Copy(response.Data, &data)
	return data, err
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

func FindOne(filter, projection m.BsonMap) (data Banner, statusCode int, err error) {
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

func FindMany(filter, projection m.BsonMap, pagination *h.SortPagination) (data []Banner, statusCode int, err error) {
	if _, ok := filter["status"]; !ok {
		filter["status"] = "active" // get only active ones
	}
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

func AttachMedia(data []Banner) {
	// collate ids first
	ids := []string{}
	for _, a := range data {
		ids = append(ids, a.MediaIds...)
	}
	if len(ids) > 0 {
		mediaMap, err := md.GetByIds(ids, m.BsonMap{"_id": 1, "url": 1})
		if err == nil {
			for i := range data {
				mids := data[i].MediaIds
				for _, a := range mids {
					media := mediaMap[a]
					if media.Url != "" {
						data[i].Media = append(data[i].Media, media)
					}
				}
				data[i].MediaIds = nil
			}
		}
	}
}

func List(filter, projection m.BsonMap, pagination *h.SortPagination, token string) (data []Banner, statusCode int, err error) {
	proj := DefaultProjection
	if projection != nil {
		proj = projection
	}
	filter["status"] = "active" // banners status is lowered case :(((
	arr := m.HandleProjection(&proj)
	where, values := m.HandleOperators(filter, 0)

	// append date filters
	now := time.Now()
	values["time0"] = now.Format(time.TimeOnly)
	// since the value of startDate and endDate is combination of start / end date and start / end time
	values["startDate0"] = h.GetEnd(now, 0, 0, 0)                                                                                // need to make start date be end of day
	values["endDate0"] = h.GetStart(now, 0, 0, 0)                                                                                // then end date be start of day
	where = append(where, "CASE WHEN a.`startDate` IS NOT NULL THEN a.`startDate` <= $startDate0 ELSE 1 END")                    // need to put someting in ELSE
	where = append(where, "CASE WHEN a.`endDate` IS NOT NULL THEN a.`endDate` >= $endDate0 ELSE 1 END")                          // need to put someting in ELSE
	where = append(where, "CASE WHEN a.`startTime` IS NOT NULL AND a.`startTime` != '' THEN a.`startTime` <= $time0 ELSE 1 END") // need to put someting in ELSE
	where = append(where, "CASE WHEN a.`endTime` IS NOT NULL AND a.`endTime` != '' THEN a.`endTime` >= $time0 ELSE 1 END")       // need to put someting in ELSE
	whereStmt := ""
	if len(where) > 0 {
		whereStmt = "WHERE " + strings.Join(where, " AND ")
	}
	sql := strings.Join(
		[]string{
			"SELECT " + strings.Join(arr, ", "),
			"FROM `" + module + "` as a",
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
		resp, err := u.RawQuery(
			m.QueryData{
				CountField: cf,
				Raw: strings.Join(
					[]string{
						"SELECT COUNT(" + cf + ") as `total`",
						"FROM " + module + " AS a ",
						whereStmt,
					},
					" ",
				),
				Values: values,
			},
			token,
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

	res, err := u.RawQuery(
		m.QueryData{
			Raw:    sql,
			Values: values,
		},
		token,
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
