package recipe

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"

	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
	md "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/media"
	p "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/product"
	prj "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/project"
)

const Module = "recipes"

var DefaultProjection = m.BsonMap{
	"_id":          1,
	"name":         1,
	"description":  1,
	"rawMaterials": 1,
	"status":       1,
	"createdAt":    1,
}

type RawMaterial struct {
	Quantity  int    `json:"quantity,omitempty"`
	ProductId string `json:"productId,omitempty"`
	VariantId string `json:"variantId,omitempty"`

	Name    string            `json:"name,omitempty"`
	Sku     string            `json:"sku,omitempty"`
	Details map[string]string `json:"details,omitempty" url:"-"`
	Uom     string            `json:"uom,omitempty"`
}

type Recipe struct {
	ID           interface{}   `json:"_id,omitempty"`
	VariantId    string        `json:"variantId,omitempty"`
	Status       string        `json:"status,omitempty" url:"status" validate:"required"`
	ProjectId    string        `json:"projectId,omitempty" url:"projectId" validate:"required"`
	Name         string        `json:"name,omitempty" validate:"required"`
	Description  string        `json:"description,omitempty"`
	ImageId      string        `json:"imageId,omitempty"`
	RawMaterials []RawMaterial `json:"rawMaterials,omitempty" url:"rawMaterials" validate:"required,min=1"`
	CreatedAt    *time.Time    `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt    *time.Time    `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`

	// search
	Search string `json:"search,omitempty" url:"search"`

	// linked data
	Project *prj.Project `json:"project,omitempty"`
	Image   *md.Media    `json:"image,omitempty"`
}

func UnmarshalMany(response s.Response) (data []Recipe, err error) {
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

func UnmarshalResponse(resp s.Response) (data Recipe, err error) {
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

func Raw(filter, projection m.BsonMap, pagination *h.SortPagination) (s.Response, error) {
	proj := DefaultProjection
	if len(projection) > 0 {
		proj = projection
	}
	request := s.Request{
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/raw",
		Method: "POST",
		Body: m.RawData{
			Data:       filter,
			Projection: &proj,
			Meta:       pagination,
		},
	}

	return request.Consume()
}

func FindOne(filter, projection m.BsonMap) (data Recipe, statusCode int, err error) {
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

func FindMany(filter, projection m.BsonMap, pagination *h.SortPagination) (data []Recipe, statusCode int, err error) {
	if _, ok := filter["status"]; !ok { // set status filter since this is indexed
		filter["status"] = []string{"ACTIVE", "INACTIVE"}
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

func (data *Recipe) Insert() (err error) {
	request := s.Request{
		Uri:    cfg.Services[Module] + "/api/v1/" + Module,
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

func (data *Recipe) Update() (err error) { // for updating metadata also
	res, err := (s.Request{
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/" + data.ID.(string),
		Method: "PUT",
		Body:   data,
	}).Consume()
	if err != nil {
		return err
	}

	*data, err = UnmarshalResponse(res)

	return err
}

func DeleteById(ID string) (err error) {
	return (&Recipe{ID: ID, Status: "INACTIVE"}).Update()
}

func HardDeleteById(ID string) (err error) {
	request := s.Request{
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/" + ID,
		Method: "DELETE",
	}
	_, err = request.Consume()
	return
}

func (data *Recipe) AttachProject(token string) (err error) { // for updating metadata also
	arr := []prj.Project{}
	mod := "projects"
	res, err := (s.Request{
		Uri:    cfg.Services[mod] + "/api/v1/" + mod + "/find-by-ids", // need to use find by ids to set projection
		Method: "POST",
		Header: s.Header{Authorization: token},
		Body: m.MultipleId{
			ID: []string{data.ProjectId},
			Projection: &m.BsonMap{
				"_id":  1,
				"name": 1,
			},
		},
	}).Consume()
	if err != nil {
		return err
	}

	err = prj.UnmarshalArray(&arr, &res)
	if err == nil && len(arr) > 0 {
		data.ProjectId = ""
		data.Project = &arr[0]
	}

	return err
}

func (data *Recipe) AttachMedia() {
	res, err := md.FindById(data.ImageId)
	if err == nil {
		media := md.Media{}
		err = media.UnmarshalResponse(&res)
		if err == nil {
			data.ImageId = ""
			data.Image = &md.Media{
				Url: media.Url,
			}
		}
	}
}

func List(filter, projection m.BsonMap, pagination *h.SortPagination) (data []Recipe, statusCode int, err error) {
	proj := DefaultProjection
	if projection != nil {
		proj = projection
	}

	delete(proj, "rawMaterials") // ensure not included
	arr := m.HandleProjection(&proj)
	arr = append(arr, "`rawMaterials`") // nned to separate to not have prefix a.
	where, values := m.HandleOperators(filter, 0)
	whereStmt := ""
	if len(where) > 0 {
		whereStmt = "WHERE " + strings.Join(where, " AND ")
	}
	letStmt := "LET `rawMats` = a.`rawMaterials`, "
	letStmt += "`rawMaterials` = " +
		"ARRAY " +
		"CASE WHEN v.variantId IS NOT MISSING THEN " +
		"(SELECT `uom`, v.`quantity`, b.`_id` as `productId`, d.`_id` as `variantId`, b.`name`, d.`sku`, d.`details` FROM products AS b " +
		"INNER JOIN product_variants AS d on d.`productId` = META(b).id " +
		"LET `uom` = (SELECT c.`abbreviation` FROM unit_of_measures as c WHERE META(c).id = b.`uomId`)[0].`abbreviation`" +
		"WHERE " +
		"META(b).id = v.`productId` AND " +
		"META(d).id = v.variantId)[0] " +
		"ELSE " +
		"(SELECT `uom`, v.`quantity`, b.`_id` as `productId`, b.`name`, b.`sku` FROM products AS b " +
		"LET `uom` = (SELECT c.`abbreviation` FROM unit_of_measures as c WHERE META(c).id = b.`uomId`)[0].`abbreviation`" +
		"WHERE META(b).id = v.`productId`)[0] END " +
		"FOR v IN `rawMats` " +
		"END"
	sql := strings.Join(
		[]string{
			"SELECT " + strings.Join(arr, ", "),
			"FROM `" + Module + "` as a",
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
		resp, err := p.RawQuery(
			m.QueryData{
				CountField: cf,
				Raw: strings.Join(
					[]string{
						"SELECT COUNT(" + cf + ") as `total`",
						"FROM " + Module + " AS a ",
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

	res, err := p.RawQuery(
		m.QueryData{
			Raw:    sql,
			Values: values,
		},
	)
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
