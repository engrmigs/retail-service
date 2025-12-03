package menu

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/kataras/iris/v12"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"

	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
	md "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/media"
	p "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/product"
)

const (
	module     = "menus"
	timeLayout = "15:04:05"
)

var DefaultProjection = m.BsonMap{
	"name":                1,
	"sku":                 1,
	"imageId":             1,
	"price":               1,
	"basePrice":           1,
	"tax":                 1,
	"discountComputation": 1,
	"discountPrice":       1,
	"translation":         1,
	"availableDateFrom":   1,
	"availableDateTo":     1,
	"availableTimeFrom":   1,
	"availableTimeTo":     1,
	"preparationTime":     1,
}

type RawMaterial struct {
	Quantity  int    `json:"quantity,omitempty"`
	ProductId string `json:"productId,omitempty"`
	VariantId string `json:"variantId,omitempty"`

	// stocks fields
	BranchStockId  string `json:"branchStockId,omitempty"`
	TotalRemaining int    `json:"totalRemaining,omitempty"`
	Status         string `json:"status,omitempty"`
	TrackQuantity  *bool  `json:"trackQuantity,omitempty"`

	// product field
	Name    string            `json:"name,omitempty"`
	Details map[string]string `json:"details,omitempty"`
}

type Recipe struct {
	ID           interface{}       `json:"_id,omitempty"`
	Name         string            `json:"name,omitempty" validate:"required"`
	Description  string            `json:"description,omitempty"`
	ImageId      string            `json:"imageId,omitempty"`
	RawMaterials []RawMaterial     `json:"rawMaterials,omitempty"`
	Translation  map[string]string `json:"translation,omitempty"`

	Quantity   *int    `json:"quantity,omitempty"`
	Price      float64 `json:"price,omitempty"`
	TotalPrice float64 `json:"totalPrice,omitempty"`

	// for zatca
	BasePrice float64 `json:"basePrice,omitempty"`
	Tax       float64 `json:"tax,omitempty"`
	TaxAmount float64 `json:"-"`

	// linked data
	Image       *md.Media `json:"image,omitempty"`
	IsAvailable *bool     `json:"isAvailable,omitempty"`

	VariantId   string `json:"variantId,omitempty"`
	VariantName string `json:"variantName,omitempty"`

	// for recipe variants
	Variants            []Recipe                     `json:"variants,omitempty"`
	Details             map[string]string            `json:"details,omitempty"`
	DetailsTranslation  map[string]map[string]string `json:"detailsTranslation,omitempty"`
	VariantRawMaterials []RawMaterial                `json:"variantRawMaterials,omitempty"`
	Attributes          []p.ProductAttribute         `json:"attributes,omitempty"`
}

type Menu struct {
	ID                  interface{} `json:"_id,omitempty"`
	Name                string      `json:"name,omitempty" validate:"required"`
	Sku                 string      `json:"sku,omitempty" validate:"required"`
	Status              string      `json:"status,omitempty" url:"status" validate:"required"`
	ProjectId           string      `json:"projectId,omitempty"`
	BranchIds           []string    `json:"branchIds,omitempty" url:"branchIds,omitempty" example:"65cc60a08c9fce770911f971,65cc60a08c9fce770911f972"`
	CategoryIds         []string    `json:"categoryIds,omitempty" url:"categoryIds"`
	ImageId             string      `json:"imageId,omitempty"`
	Description         string      `json:"description,omitempty"`
	Recipes             []Recipe    `json:"recipes,omitempty" url:"recipes"`
	RelatedRecipes      []Recipe    `json:"relatedRecipes,omitempty" url:"relatedRecipes"`
	BasePrice           float64     `json:"basePrice,omitempty" url:"basePrice" validate:"required"`
	Price               float64     `json:"price,omitempty" url:"price"`
	Tax                 float64     `json:"tax,omitempty" url:"tax"`
	DiscountComputation float64     `json:"discountComputation,omitempty"`
	DiscountPrice       float64     `json:"discountPrice,omitempty"`
	AvailableDateFrom   *time.Time  `json:"availableDateFrom,omitempty"`
	AvailableDateTo     *time.Time  `json:"availableDateTo,omitempty"`
	AvailableTimeFrom   string      `json:"availableTimeFrom,omitempty"`
	AvailableTimeTo     string      `json:"availableTimeTo,omitempty"`
	PreparationTime     float64     `json:"preparationTime,omitempty"`
	CreatedAt           *time.Time  `json:"createdAt,omitempty"`
	UpdatedAt           *time.Time  `json:"updatedAt,omitempty"`

	// search
	Search string `json:"search,omitempty" url:"search"`

	// linked data
	Image             *md.Media `json:"image,omitempty"`
	IsAvailable       *bool     `json:"isAvailable,omitempty"`
	HasRecipeVariants *bool     `json:"hasRecipeVariants,omitempty"`
	HasRelatedRecipes *bool     `json:"hasRelatedRecipes,omitempty"`

	// new field
	Translation map[string]string `json:"translation,omitempty"`
}

func UnmarshalResponse(response s.Response) (data Menu, err error) {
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

func UnmarshalMany(resp s.Response) (data []Menu, err error) {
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

func FindBySku(filter m.BsonMap) (data Menu, statusCode int, err error) {
	projection := m.BsonMap{
		"_id": 1,
	}

	// get products first``
	arr, statusCode, err := List(filter, projection, nil)
	if err != nil {
		return data, statusCode, err
	}
	// ValidateAvailability(&arr)

	if len(arr) > 0 {
		if len(arr) > 1 {
			return data, 409, errors.New("SKU409")
		} else {
			data = arr[0]
		}
	} else {
		return data, 404, errors.New("SKU404")
	}

	return data, 0, nil
}

func Raw(filter, projection m.BsonMap, pagination *h.SortPagination) (response s.Response, err error) {
	filter["status"] = "ACTIVE" // get only active menus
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

func FindByFilter(filter, projection m.BsonMap) (data Menu, err error) {
	response, err := Raw(filter, projection, nil)
	if err != nil {
		return data, err
	}

	return UnmarshalResponse(response)
}

func FindByIds(ids []string) (products []Menu, err error) {
	res, err := Raw(m.BsonMap{"_id": m.BsonMap{"$in": ids}}, nil, &h.SortPagination{Page: 1, Limit: len(ids)})

	if err != nil {
		return
	}

	if res.StatusCode != iris.StatusOK {
		err = errors.New(res.Message)
		return
	}
	products, err = UnmarshalMany(res)

	return
}

func FindById(ID string, projection m.BsonMap) (data Menu, err error) {
	return FindByFilter(m.BsonMap{"_id": ID}, projection)
}

func AppendImages(data *[]Menu) []string {
	// get medias
	mids, mnids := []string{}, []string{}
	for _, a := range *data {
		mnids = append(mnids, fmt.Sprint(a.ID))
		mids = append(mids, a.ImageId)
		for _, b := range a.Recipes {
			mids = append(mids, b.ImageId)
			for _, v := range b.Variants {
				mids = append(mids, v.ImageId)
			}
		}
		for _, b := range a.RelatedRecipes {
			mids = append(mids, b.ImageId)
			for _, v := range b.Variants {
				mids = append(mids, v.ImageId)
			}
		}
	}
	if len(mids) > 0 {
		images, err := md.GetByIds(mids, m.BsonMap{
			"thumbUrl": 1,
		})
		if err == nil {
			arr := *data
			for i, a := range arr {
				// assign
				image := images[a.ImageId]
				arr[i].ImageId = "" // empty
				arr[i].Image = &image
				for j, b := range a.Recipes {
					rcpImage := images[b.ImageId]
					arr[i].Recipes[j].ImageId = "" // empty
					arr[i].Recipes[j].Image = &rcpImage
					for k, v := range b.Variants {
						imgId := v.ImageId
						image := images[imgId]
						if imgId == "" {
							image = rcpImage
						}
						arr[i].Recipes[j].Variants[k].ImageId = "" // empty
						arr[i].Recipes[j].Variants[k].Image = &image
					}
				}
				for j, b := range a.RelatedRecipes {
					rcpImage := images[b.ImageId]
					arr[i].RelatedRecipes[j].ImageId = "" // empty
					arr[i].RelatedRecipes[j].Image = &rcpImage
					for k, v := range b.Variants {
						imgId := v.ImageId
						image := images[imgId]
						if imgId == "" {
							image = rcpImage
						}
						arr[i].RelatedRecipes[j].Variants[k].ImageId = "" // empty
						arr[i].RelatedRecipes[j].Variants[k].Image = &image
					}
				}
			}
			*data = arr
		}
	}

	return mnids
}

func getRawMatsStatement(alias, rawMatsField, loopAlias, branchFilter string) string {
	return "LET `rawMats" + alias + "` = " + alias + "." + rawMatsField + ", " +
		rawMatsField + " = " +
		"ARRAY " +
		"CASE WHEN " + loopAlias + ".variantId IS NOT MISSING THEN " +
		"(SELECT " + loopAlias + ".`quantity`, c.`_id` as `branchStockId`, c.`productId`, c.`variantId`, c.`totalRemaining`, c.`status`, c.`trackQuantity`, `name`, `details`" +
		"FROM branch_stocks AS c " +
		"LET `name` = (SELECT d.`name` FROM products AS d WHERE META(d).id = c.productId)[0].`name`, " +
		"`details` = (SELECT e.`details` FROM product_variants AS e WHERE META(e).id = c.variantId)[0].`details` " +
		"WHERE " +
		"c.`productId` = " + loopAlias + ".`productId` AND " +
		"c.`variantId` = " + loopAlias + ".`variantId` " +
		branchFilter + " LIMIT 1)[0] " +
		"ELSE " +
		"(SELECT " + loopAlias + ".`quantity`, c.`_id` as `branchStockId`, c.`productId`,c.`totalRemaining`, c.`status`, c.`trackQuantity`, `name` " +
		"FROM branch_stocks AS c " +
		"LET `name` = (SELECT d.`name` FROM products AS d WHERE META(d).id = c.productId)[0].`name` " +
		"WHERE " +
		"c.`productId` = " + loopAlias + ".`productId` " +
		branchFilter + " LIMIT 1)[0] END " +
		"FOR " + loopAlias + " IN `rawMats" + alias + "` " +
		"END "
}

func List(filter, projection m.BsonMap, pagination *h.SortPagination) (data []Menu, statusCode int, err error) {
	proj := DefaultProjection
	if projection != nil {
		proj = projection
	}
	searchStr := ""
	sku := ""
	if search, ok := filter["search"]; ok {
		searchStr, _ = search.(string)
		delete(filter, "search")
	}
	if s, ok := filter["sku"]; ok {
		sku, _ = s.(string)
		delete(filter, "sku")
	}

	// if there is branchIds passed, set as branch stocks filter
	branchFilter := ""
	bid, ok := filter["branchIds"].(string)
	if ok {
		branchFilter = " AND c.`branchId` = $branchId0 "
		delete(filter, "branchIds")
	}

	filter["status"] = "ACTIVE"

	delete(proj, "recipes")        // ensure not included
	delete(proj, "relatedRecipes") // ensure not included

	proj["categoryIds"] = 1
	arr := m.HandleProjection(&proj)
	arr = append(arr, "`recipes`") // nned to separate to not have prefix a.
	where, values := m.HandleOperators(filter, 0)
	whereStmt := ""
	if len(where) > 0 {
		whereStmt = "WHERE " + strings.Join(where, " AND ")
	}

	if searchStr != "" {
		values["search0"] = strings.ToLower(searchStr)
		whereStmt += " AND ( REGEXP_CONTAINS(LOWER(a.`name`), $search0) OR REGEXP_CONTAINS(LOWER(a.`sku`), $search0) )"
	} else if sku != "" { // if using barcode scanner
		values["sku0"] = strings.ToLower(sku)
		whereStmt += " AND LOWER(a.`sku`) = $sku0"
	}
	if ok {
		values["branchId0"] = bid
		whereStmt += " AND ANY v IN a.`branchIds` SATISFIES v = $branchId0 END "
	}
	recipeVariantsLetStmt := ", `variants` = " +
		"ARRAY " +
		"(SELECT f.`_id`, f.`details`, f.`detailsTranslation`, f.`imageId`, x.`price`, `variantRawMaterials` FROM recipe_variants AS f " + getRawMatsStatement("f", "`variantRawMaterials`", "y", branchFilter) + " WHERE META(f).id = x._id)[0] " +
		"FOR x IN v.`variants` " +
		"END" +
		", `attributes` = (SELECT g.`name`, g.`nameTranslation`, g.`options`, g.`optionsTranslation` FROM recipe_attributes as g WHERE g.`recipeId` = v.`recipeId` ORDER BY g.`createdAt` ASC LIMIT 999)"
	recipeLetStmt := getRawMatsStatement("b", "`rawMaterials`", "x", branchFilter)
	letArray := []string{"`rawRecipes` = a.`recipes`", "`rawRelatedRecipes` = a.`relatedRecipes`"}
	arr = append(arr, "`relatedRecipes`") // nned to separate to not have prefix a.
	letArray = append(letArray, "`relatedRecipes` = "+
		"ARRAY "+
		"(SELECT v.`price`, v.`variantId`, b.`_id`, b.`name`, `rawMaterials`, b.`imageId`, b.`translation`, `variants`, `attributes` FROM recipes AS b "+recipeLetStmt+recipeVariantsLetStmt+" WHERE META(b).id = v.`recipeId`)[0] "+
		"FOR v IN `rawRelatedRecipes` "+
		"END")
	letArray = append(letArray, "`recipes` = "+
		"ARRAY "+
		"(SELECT v.`quantity`, b.`_id`, b.`name`, `rawMaterials`, b.`imageId`, b.`translation`, `variants`, `attributes` FROM recipes AS b "+recipeLetStmt+recipeVariantsLetStmt+" WHERE META(b).id = v.`recipeId`)[0] "+
		"FOR v IN `rawRecipes` "+
		"END ")
	letStmt := "LET " + strings.Join(letArray, ", ")
	sql := strings.Join(
		[]string{
			"SELECT " + strings.Join(arr, ", "),
			"FROM `" + module + "` as a",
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
						"FROM " + module + " AS a ",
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

	AppendImages(&data)
	AppendTranslations(&data)

	return
}

func (data Menu) isCurrentlyAvailable() bool {
	adf := data.AvailableDateFrom
	adt := data.AvailableDateTo
	atf := data.AvailableTimeFrom
	att := data.AvailableTimeTo

	now := time.Now()
	// check first if current date is before the set avalabale date from
	if adf != nil {
		if now.Before(*adf) {
			return false // return unavailable
		}
	}

	// check if current date is after the end of day of the set avalabale date to
	if adt != nil {
		to := *adt
		// now + 1 day - 1 sec
		if now.After(to.AddDate(0, 0, 1).Add(time.Duration(-1) * time.Second)) {
			return false // return unavailable
		}
	}

	// if current time is before the available time
	if atf != "-" && atf != "" {
		parsedTime, e := time.Parse(timeLayout, atf+":00")
		if e != nil {
			parsedTime, _ = time.Parse("03:04 PM", atf)
		}
		nowParsedTime, _ := time.Parse(timeLayout, now.Format(timeLayout))
		if nowParsedTime.Before(parsedTime) {
			return false // return unavailable
		}
	}

	// if current time is after the available time stol
	if att != "-" && att != "" {
		parsedTime, e := time.Parse(timeLayout, att+":59")
		if e != nil {
			parsedTime, _ = time.Parse("03:04 PM", att)
		}
		nowParsedTime, _ := time.Parse(timeLayout, now.Format(timeLayout))
		if nowParsedTime.After(parsedTime) {
			return false // return unavailable
		}
	}

	return true
}

func ValidateAvailability(data *[]Menu) {
	arr := *data
	for i, a := range arr {
		isAvailable := a.isCurrentlyAvailable() // check if available on current date and time
		if isAvailable {
			// check first if raw materials of each recipe have stocks
		recipeLoop:
			for j, b := range a.Recipes {
				recipeQuantity := h.Int(b.Quantity) // quantity of recipe per menu
				if recipeQuantity == 0 {
					recipeQuantity = 1 // set default count
				}

				// set recipe isAvailable as default which in here is true
				arr[i].Recipes[j].IsAvailable = &isAvailable

				// if no variants
				for _, c := range b.RawMaterials {
					// if stocks of the raw material / product is not active
					if c.Status != "ACTIVE" {
						isAvailable = false // mark as unavailable
						break recipeLoop    // break the checking of other recipes and their raw materials
					}

					// if stocks of any raw materials / products is not enough to make a menu, mark the menu as unavailable:
					// if current stocks of a raw material / product is less than number of raw mats / products times number of recipe per menu
					if h.IsTrue(c.TrackQuantity) && c.TotalRemaining < c.Quantity*recipeQuantity {
						isAvailable = false // mark as unavailable
						break recipeLoop    // break the checking of other recipes and their raw materials
					}
				}

				// if has variants, check each varaint raw mats if available
				variantsLen := len(b.Variants)
				if variantsLen > 0 {
					unavailableCount := 0
					for k, c := range b.Variants {
						isRecipeVariantAvailable := true
						variantRawMaterials := c.VariantRawMaterials
						if len(variantRawMaterials) == 0 { //meaning raw materials of the variant is not available to branch
							isRecipeVariantAvailable = false
						} else {
						variantRecipeRawMatsLoop:
							for _, d := range variantRawMaterials {
								// if stocks of the raw material / product is not active
								if d.Status != "ACTIVE" {
									isRecipeVariantAvailable = false // mark as unavailable
									break variantRecipeRawMatsLoop   // break the checking of other recipes and their raw materials
								}

								// if stocks of any raw materials / products is not enough to make a menu, mark the menu as unavailable:
								// if current stocks of a raw material / product is less than number of raw mats / products times number of recipe per menu
								if h.IsTrue(d.TrackQuantity) && d.TotalRemaining < d.Quantity*recipeQuantity {
									isRecipeVariantAvailable = false // mark as unavailable
									break variantRecipeRawMatsLoop   // break the checking of other recipes and their raw materials
								}
							}
						}

						if !isRecipeVariantAvailable {
							unavailableCount++ // increase the counter for checking if whole recipe is avaialbe or not
						}
						arr[i].Recipes[j].Variants[k].IsAvailable = &isRecipeVariantAvailable
					}

					if unavailableCount == variantsLen { // if all variants are unavailable
						isAvailable = false // mark as the recipe as unavailable thus marking the whole menu as unavailable
						break recipeLoop    // break the checking of other recipes and their raw materials
					}
				}
			}
		}

		arr[i].IsAvailable = &isAvailable

		// then check if raw materials of each related recipe have stocks
		for j, b := range a.RelatedRecipes {
			recipeQuantity := h.Int(b.Quantity) // quantity of recipe per menu
			if recipeQuantity == 0 {
				recipeQuantity = 1 // set default count
			}
			isRelatedRecipeAvailable := true
			for _, c := range b.RawMaterials {
				// if stocks of the raw material / product is not active
				if c.Status != "ACTIVE" {
					isRelatedRecipeAvailable = false // mark as unavailable
					break                            // break the checking of other raw materials
				}

				// if stocks of any raw materials / products is not enough to make a recipe, mark the related recipe as unavailable:
				// if current stocks of a raw material / product is less than number of raw mats / products
				if h.IsTrue(c.TrackQuantity) && c.TotalRemaining < c.Quantity*recipeQuantity {
					isRelatedRecipeAvailable = false // mark as unavailable
					break                            // break the checking of other raw materials
				}
			}
			// if has variants, check each varaint raw mats if available
			variantsLen := len(b.Variants)
			if variantsLen > 0 {
				// if has variants, check each varaint raw mats if available
				unavailableCount := 0
				for k, c := range b.Variants {
					isRecipeVariantAvailable := true
					variantRawMaterials := c.VariantRawMaterials
					if len(variantRawMaterials) == 0 { //meaning raw materials of the variant is not available to branch
						isRecipeVariantAvailable = false
					} else {
					variantRelatedRecipeRawMatsLoop:
						for _, d := range variantRawMaterials {
							// if stocks of the raw material / product is not active
							if d.Status != "ACTIVE" {
								isRecipeVariantAvailable = false      // mark as unavailable
								break variantRelatedRecipeRawMatsLoop // break the checking of other recipes and their raw materials
							}

							// if stocks of any raw materials / products is not enough to make a menu, mark the menu as unavailable:
							// if current stocks of a raw material / product is less than number of raw mats / products times number of recipe per menu
							if h.IsTrue(d.TrackQuantity) && d.TotalRemaining < d.Quantity*recipeQuantity {
								isRecipeVariantAvailable = false      // mark as unavailable
								break variantRelatedRecipeRawMatsLoop // break the checking of other recipes and their raw materials
							}
						}
					}
					if !isRecipeVariantAvailable {
						unavailableCount++ // increase the counter for checking if whole recipe is avaialbe or not
					}
					arr[i].RelatedRecipes[j].Variants[k].IsAvailable = &isRecipeVariantAvailable
				}

				if unavailableCount == variantsLen { // if all variants are unavailable
					isRelatedRecipeAvailable = false // mark as the recipe as unavailable thus marking the whole menu as unavailable
				}
			}

			arr[i].RelatedRecipes[j].IsAvailable = &isRelatedRecipeAvailable
		}
	}

	*data = arr
}

// for explicit call from List controller to not return recipes anymore
func EmptyRecipes(data *[]Menu, emptyAll bool) {
	arr := *data
	for i := range arr {
		hasRecipeVariants := false
		for j := range arr[i].Recipes {
			arr[i].Recipes[j].Quantity = nil // empty quantity since unecessary
			for k := range arr[i].Recipes[j].Variants {
				hasRecipeVariants = true
				arr[i].Recipes[j].Variants[k].VariantRawMaterials = nil // empty
			}
			arr[i].Recipes[j].RawMaterials = nil // empty to not return
		}
		if !hasRecipeVariants {
			arr[i].Recipes = nil
		}
		arr[i].HasRecipeVariants = &hasRecipeVariants
		rrlen := len(arr[i].RelatedRecipes) > 0
		arr[i].HasRelatedRecipes = &rrlen
		for j := range arr[i].RelatedRecipes {
			arr[i].RelatedRecipes[j].RawMaterials = nil // empty to not return anymore
		}
		if emptyAll {
			arr[i].Recipes = nil
			arr[i].RelatedRecipes = nil
		}
	}
	*data = arr
}

func (data *Menu) EmptyAvailability() {
	data.AvailableDateFrom = nil
	data.AvailableDateTo = nil
	data.AvailableTimeFrom = ""
	data.AvailableTimeTo = ""
	data.PreparationTime = 0
}

func (data Menu) GetRecipeMap() map[string]*Recipe {
	temp := map[string]*Recipe{}
	rs := data.Recipes
	for i := range rs {
		temp[rs[i].ID.(string)] = &rs[i]
	}

	return temp
}

func (data Menu) GetRelatedRecipeMap() map[string]*Recipe {
	temp := map[string]*Recipe{}
	rrs := data.RelatedRecipes
	for i := range rrs {
		temp[rrs[i].ID.(string)] = &rrs[i]
	}

	return temp
}

func AppendTranslations(data *[]Menu) {
	arr := *data
	for i := range arr {
		recipes := arr[i].Recipes
		for j := range recipes {
			recipes[j].AppendVariantsTranslations()
		}
		arr[i].Recipes = recipes
		relatedRecipes := arr[i].RelatedRecipes
		for j := range relatedRecipes {
			relatedRecipes[j].AppendVariantsTranslations()
		}
		arr[i].RelatedRecipes = relatedRecipes
	}
	*data = arr
}

func (data *Recipe) AppendVariantsTranslations() {
	variants := data.Variants
	attributes := data.Attributes
	if len(data.Variants) > 0 {
		// if no attributes yet, fetch first
		if len(attributes) == 0 {
			response, err := p.RawQuery(m.QueryData{
				Raw: "SELECT a.`name`, a.`options`, a.`nameTranslation`, a.`optionsTranslation` FROM recipe_attributes AS a WHERE a.`recipeId` = $recipeId;",
				Values: m.BsonMap{
					"recipeId": data.ID,
				},
			})
			if err != nil {
				return
			}
			h.Copy(response.Data, &attributes)
		}

		attributesMap := map[string]p.ProductAttribute{}
		languages := map[string]bool{}
		for _, a := range attributes {
			attributesMap[a.Name] = a
			// collate all languages for variantstranslations
			for k := range a.NameTranslation {
				languages[k] = true
			}
		}
		for i := range variants {
			if variants[i].DetailsTranslation == nil {
				details := variants[i].Details
				detailsTranslation := map[string]map[string]string{}
				for attribute, option := range details {
					nameTranslation := attributesMap[attribute].NameTranslation
					optionsTranslation := attributesMap[attribute].OptionsTranslation
					for k := range languages {
						translatedName := nameTranslation[k]
						translatedOption := optionsTranslation[k][option]
						if translatedName != "" && translatedOption != "" {
							if detailsTranslation[k] == nil {
								detailsTranslation[k] = map[string]string{}
							}
							detailsTranslation[k][translatedName] = translatedOption
						}
					}
				}
				variants[i].DetailsTranslation = detailsTranslation
			}
		}

		data.Variants = variants
	}
}

func (data *Menu) RemoveExcludedAttributes() {
	recipes := data.Recipes
	for i := range recipes {
		// check for inactive variants and remove the option if all variants with that option is inactive
		variants := recipes[i].Variants
		if len(variants) > 0 {
			attributes := recipes[i].Attributes
			attributesMap := map[string]map[string]int{} // count all active
			for _, variant := range variants {
				for k, v := range variant.Details {
					if attributesMap[k] == nil {
						attributesMap[k] = map[string]int{}
					}
					attributesMap[k][v]++
				}
			}

			// if there is an attribute.option with zero value, remove that option from the attribute
			newAttributes := []p.ProductAttribute{}
			newAttributesMap := map[string][]string{}
			attrbutesMap := map[string]p.ProductAttribute{} // for getting translations
			for _, a := range attributes {
				name := a.Name
				attrbutesMap[name] = a
				for _, o := range a.Options {
					if attributesMap[name][o] > 0 {
						newAttributesMap[name] = append(newAttributesMap[name], o)
					}
				}
			}
			for k, v := range newAttributesMap {
				newAttributes = append(newAttributes, p.ProductAttribute{
					Name:               k,
					Options:            v,
					NameTranslation:    attrbutesMap[k].NameTranslation,
					OptionsTranslation: attrbutesMap[k].OptionsTranslation,
				})
			}
			recipes[i].Attributes = newAttributes
		}
	}

	relatedRecipes := data.RelatedRecipes
	for i := range relatedRecipes {
		// check for inactive variants and remove the option if all variants with that option is inactive
		variants := relatedRecipes[i].Variants
		if len(variants) > 0 {
			attributes := relatedRecipes[i].Attributes
			attributesMap := map[string]map[string]int{} // count all active
			for _, variant := range variants {
				for k, v := range variant.Details {
					if attributesMap[k] == nil {
						attributesMap[k] = map[string]int{}
					}
					attributesMap[k][v]++
				}
			}

			// if there is an attribute.option with zero value, remove that option from the attribute
			newAttributes := []p.ProductAttribute{}
			newAttributesMap := map[string][]string{}
			attrbutesMap := map[string]p.ProductAttribute{} // for getting translations
			for _, a := range attributes {
				name := a.Name
				attrbutesMap[name] = a
				for _, o := range a.Options {
					if attributesMap[name][o] > 0 {
						newAttributesMap[name] = append(newAttributesMap[name], o)
					}
				}
			}
			for k, v := range newAttributesMap {
				newAttributes = append(newAttributes, p.ProductAttribute{
					Name:               k,
					Options:            v,
					NameTranslation:    attrbutesMap[k].NameTranslation,
					OptionsTranslation: attrbutesMap[k].OptionsTranslation,
				})
			}
			relatedRecipes[i].Attributes = newAttributes
		}
	}

	data.Recipes = recipes
	data.RelatedRecipes = relatedRecipes
}

func (data *Recipe) ComputeAmounts(quantity float64) {
	if data.Price > 0 && data.Tax == 0 {
		data.Tax = 15 // set tax percentage
		price := data.Price
		basePrice := h.GetMonetaryValue(price / 1.15)
		data.BasePrice = basePrice
		data.TaxAmount = h.GetMonetaryValue(price - basePrice)
		data.TotalPrice = h.GetMonetaryValue(price * quantity)
	}
}

func PrintSql(sql string, values m.BsonMap) {
	for k, v := range values {
		if val, ok := v.(string); ok {
			sql = strings.ReplaceAll(sql, "$"+k, `"`+val+`"`)
		} else {
			arr := []string{}
			h.Copy(v, &arr)
			if len(arr) > 0 {
				s := "["
				arr2 := []string{}
				for _, a := range arr {
					arr2 = append(arr2, `"`+a+`"`)
				}
				s += strings.Join(arr2, ", ")
				s += "]"
				sql = strings.ReplaceAll(sql, "$"+k, s)
			}
		}
	}

	sql = strings.ReplaceAll(sql, "ARRAY", "\nARRAY")
	sql = strings.ReplaceAll(sql, "LET", "\nLET")
	sql = strings.ReplaceAll(sql, "`rawMaterials`", "\n`rawMaterials`")
	sql = strings.ReplaceAll(sql, "`variantRawMaterials`", "\n`variantRawMaterials`")

	log.Println(sql)
}
