package product

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/kataras/iris/v12"
	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"

	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
	bs "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/branch_stock"
	md "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/media"
	rp "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/related_product"
)

const (
	module = "products"
)

type ProductAttribute struct {
	ID                 interface{}                  `json:"_id,omitempty"`
	Name               string                       `json:"name,omitempty" url:"name" validate:"required"`
	NameTranslation    map[string]string            `json:"nameTranslation,omitempty"`
	ProductId          string                       `json:"productId,omitempty" url:"productId" validate:"required"`
	MetaTitle          string                       `json:"metaTitle,omitempty" url:"metaTitle"`
	Options            []string                     `json:"options,omitempty" url:"options"`
	OptionsTranslation map[string]map[string]string `json:"optionsTranslation,omitempty"`
	Status             string                       `json:"status,omitempty" url:"status" validate:"required" example:"ACTIVE"`
	CreatedAt          *time.Time                   `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt          *time.Time                   `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
}

type ProductVariant struct {
	ID                  interface{}                  `json:"_id,omitempty"`
	ProductId           string                       `json:"productId,omitempty" url:"productId"`
	Sku                 string                       `json:"sku,omitempty" url:"sku" validate:"required"`
	Details             map[string]string            `json:"details,omitempty" url:"-"`
	DetailsTranslation  map[string]map[string]string `json:"detailsTranslation,omitempty"`
	BasePrice           float64                      `json:"basePrice,omitempty"`
	Price               float64                      `json:"price,omitempty"`
	Tax                 float64                      `json:"tax,omitempty"`
	ImageId             string                       `json:"imageId,omitempty" url:"imageId"`
	Description         string                       `json:"description,omitempty" url:"description"`
	DiscountComputation float64                      `json:"discountComputation,omitempty"`
	DiscountPrice       float64                      `json:"discountPrice,omitempty"`
	DiscountEligibility string                       `json:"discountEligibility,omitempty"`
	MaxOrder            *int                         `json:"maxOrder,omitempty"`
	MinOrder            *int                         `json:"minOrder,omitempty"`
	TrackQuantity       *bool                        `json:"trackQuantity,omitempty"`
	LowStockLimit       *int                         `json:"lowStockLimit,omitempty"`
	Status              string                       `json:"status,omitempty" url:"status" validate:"required" example:"ACTIVE"`
	CreatedAt           *time.Time                   `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt           *time.Time                   `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`

	// linked data
	Image  *md.Media `json:"image,omitempty"`
	Stocks *int      `json:"stocks,omitempty"`
}

type Product struct {
	ID                  interface{}       `json:"_id,omitempty"`
	ProjectId           string            `json:"projectId,omitempty" url:"projectId" validate:"required" example:"65cc60a08c9fce770911f971"`
	BranchIds           []string          `json:"branchIds,omitempty" url:"branchIds,omitempty" example:"65cc60a08c9fce770911f971,65cc60a08c9fce770911f972"`
	Name                string            `json:"name,omitempty" url:"name" validate:"required"`
	Description         string            `json:"description,omitempty" url:"description"`
	Sku                 string            `json:"sku,omitempty" url:"description"`
	StorefrontOptions   []string          `json:"storefrontOptions,omitempty" url:"storefrontOptions"`
	CategoryIds         []string          `json:"categoryIds,omitempty" url:"categoryIds"`
	MediaIds            []string          `json:"mediaIds,omitempty" url:"mediaIds"`
	HasVariants         *bool             `json:"hasVariants,omitempty" url:"hasVariants"`
	ManufacturedDate    string            `json:"manufacturedDate,omitempty" url:"manufacturedDate" example:"YYYY-MM-DD"`
	ExpiryDate          string            `json:"expiryDate,omitempty" url:"expiryDate" example:"YYYY-MM-DD"`
	IsPhysical          *bool             `json:"isPhysical,omitempty" url:"isPhysical"`
	Weight              string            `json:"weight,omitempty" url:"weight" example:"3"`
	Width               string            `json:"width,omitempty" url:"width" example:"3"`
	Length              string            `json:"length,omitempty" url:"length" example:"3"`
	Height              string            `json:"height,omitempty" url:"height" example:"3"`
	OutOfStockBehaviour string            `json:"outOfStockBehaviour,omitempty" url:"outOfStockBehaviour"`
	MetaTitle           string            `json:"metaTitle,omitempty" url:"metaTitle"`
	MetaDescription     string            `json:"metaDescription,omitempty" url:"metaDescription"`
	MetaKeywords        []string          `json:"metaKeywords,omitempty" url:"metaKeywords"`
	FriendlyUrl         string            `json:"friendlyUrl,omitempty" url:"friendlyUrl"`
	Redirection         string            `json:"redirection,omitempty" url:"redirection"`
	Target              string            `json:"target,omitempty" url:"target"`
	BasePrice           float64           `json:"basePrice,omitempty" url:"basePrice"`
	Price               float64           `json:"price,omitempty" url:"price"`
	Tax                 float64           `json:"tax,omitempty" url:"tax"`
	DiscountComputation float64           `json:"discountComputation,omitempty"`
	DiscountPrice       float64           `json:"discountPrice,omitempty"`
	DiscountEligibility string            `json:"discountEligibility,omitempty"`
	MaxOrder            *int              `json:"maxOrder,omitempty"`
	MinOrder            *int              `json:"minOrder,omitempty"`
	TrackQuantity       *bool             `json:"trackQuantity,omitempty"`
	LowStockLimit       *int              `json:"lowStockLimit,omitempty"`
	Status              string            `json:"status,omitempty" url:"status" validate:"required" example:"ACTIVE"`
	Translation         map[string]string `json:"translation,omitempty"`
	Returnable          *bool             `json:"returnable,omitempty" url:"returnable" validate:"required"  example:"true"`
	ReturnDays          *int              `json:"returnDays,omitempty" example:"1" url:"returnDays"`
	CreatedAt           *time.Time        `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt           *time.Time        `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`

	// Linked Data
	// Categories []c.Category       `json:"categories,omitempty"`
	Attributes         []ProductAttribute         `json:"attributes,omitempty" url:"attributes"`
	Variants           []ProductVariant           `json:"variants,omitempty"`
	Images             []md.Media                 `json:"images,omitempty"`
	Stocks             *int                       `json:"stocks,omitempty"`
	BranchStocks       []bs.BranchStock           `json:"branchStocks,omitempty"`
	VariantsMap        map[string]*ProductVariant `json:"-"` // for faster searching by variantId, make variants slice to map
	RelatedProducts    []rp.RelatedProduct        `json:"relatedProducts,omitempty"`
	HasRelatedProducts *bool                      `json:"hasRelatedProducts,omitempty"`
	RelatedProductId   string                     `json:"relatedProductId,omitempty"`

	// search
	Search string `json:"search,omitempty" url:"search"`
}

func (data *Product) Unmarshal(response s.Response) error {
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

func UnmarshalArray(data *[]Product, response *s.Response) error {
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

func UnmarshalResponse(response s.Response) (data Product, err error) {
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

func UnmarshalVariantsArray(response s.Response) (data []ProductVariant, err error) {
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

func UnmarshalMany(resp s.Response) (data []Product, err error) {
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

func RawQuery(queryData m.QueryData) (response s.Response, err error) {
	return (s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/raw-query",
		Method: "POST",
		Body:   queryData,
	}).Consume()
}

func Raw(filter, projection m.BsonMap, pagination *h.SortPagination) (response s.Response, err error) {
	filter["status"] = "ACTIVE" // get only active products
	proj := m.BsonMap{
		"name":                1,
		"sku":                 1,
		"price":               1,
		"basePrice":           1,
		"tax":                 1,
		"mediaIds":            1,
		"discountComputation": 1,
		"discountPrice":       1,
		"translation":         1,
		"maxOrder":            1,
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

func FindByFilter(filter, projection m.BsonMap) (data Product, err error) {
	response, err := Raw(filter, projection, nil)
	if err != nil {
		return data, err
	}

	return UnmarshalResponse(response)
}

func FindByIds(ids []string) (products []Product, err error) {
	res, err := Raw(m.BsonMap{"_id": m.BsonMap{"$in": ids}}, nil, &h.SortPagination{Page: 1, Limit: len(ids)})

	if err != nil {
		return
	}

	if res.StatusCode != iris.StatusOK {
		err = errors.New(res.Message)
		return
	}
	err = UnmarshalArray(&products, &res)

	return
}

func FindById(ID string, projection m.BsonMap) (data Product, err error) {
	return FindByFilter(m.BsonMap{"_id": ID}, projection)
}

func (data *Product) AppendVariantsImages() {
	variants := data.Variants
	if h.IsTrue(data.HasVariants) {
		// get medias
		mids := []string{}
		for _, v := range variants {
			mids = append(mids, v.ImageId)
		}
		if len(mids) > 0 {
			images, err := md.GetByIds(mids, m.BsonMap{
				"thumbUrl": 1,
			})
			if err == nil {
				for i, v := range variants {
					if img, ok := images[v.ImageId]; ok {
						variants[i].Image = &img
						variants[i].ImageId = "" // empty
					}
				}
				data.Variants = variants
			}
		}
	}
}

func (data *Product) AppendVariantsTranslations() {
	variants := data.Variants
	attributes := data.Attributes
	// if no attributes yet, fetch first
	if len(attributes) == 0 {
		response, err := RawQuery(m.QueryData{
			Raw: "SELECT a.`name`, a.`options`, a.`nameTranslation`, a.`optionsTranslation` FROM product_attributes AS a WHERE a.`productId` = $productId;",
			Values: m.BsonMap{
				"productId": data.ID,
			},
		})
		if err != nil {
			return
		}
		h.Copy(response.Data, &attributes)
	}
	if h.IsTrue(data.HasVariants) {
		attributesMap := map[string]ProductAttribute{}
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
						if detailsTranslation[k] == nil {
							detailsTranslation[k] = map[string]string{}
						}
						detailsTranslation[k][nameTranslation[k]] = optionsTranslation[k][option]
					}
				}
				variants[i].DetailsTranslation = detailsTranslation
			}
		}

		data.Variants = variants
	}
}

func AppendImages(data *[]Product) []string {
	// get medias
	mids, pids := []string{}, []string{}
	for _, p := range *data {
		pids = append(pids, fmt.Sprint(p.ID))
		mids = append(mids, p.MediaIds...)
	}
	if len(mids) > 0 {
		images, err := md.GetByIds(mids, m.BsonMap{
			"thumbUrl": 1,
		})
		if err == nil {
			arr := *data
			for i, p := range arr {
				pImages := []md.Media{}
				for _, id := range p.MediaIds {
					pImages = append(pImages, images[id])
				}
				// remove mediaIds
				arr[i].MediaIds = nil
				// assign
				arr[i].Images = pImages
			}
			*data = arr
		}
	}

	return pids
}

func List(filter Product, pagination *h.SortPagination) (data []Product, statusCode int, err error) {
	// remove branchIds filter
	bIds := filter.BranchIds
	// filter.BranchIds = nil

	bm := h.StructToMap(filter, "json", true)
	search := filter.Search
	if search != "" {
		delete(bm, "search")
		searchRegex := m.BsonMap{"$regex": search, "$options": "si"}
		bm["$or"] = []m.BsonMap{
			{"name": searchRegex},
			{"sku": searchRegex},
		}
	}

	response, err := Raw(bm, nil, pagination)
	statusCode = response.StatusCode
	if err != nil {
		return data, statusCode, err
	}

	data, err = UnmarshalMany(response)
	if err != nil {
		return data, 500, err
	}
	meta := response.Meta
	if meta != nil {
		*pagination = *meta
	}

	pids := AppendImages(&data)

	// get stocks
	if len(bIds) > 0 && len(pids) > 0 {
		data = AppendStocks(data, bIds[0], pids)
	}

	return data, statusCode, err
}

func list(filter, projection m.BsonMap, pagination *h.SortPagination) (response s.Response, err error) {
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

	if _, ok := filter["status"]; !ok {
		filter["status"] = "ACTIVE" // get only active products if no status filter is passed
	}
	proj := m.BsonMap{
		"name":                1,
		"sku":                 1,
		"price":               1,
		"basePrice":           1,
		"tax":                 1,
		"mediaIds":            1,
		"discountComputation": 1,
		"discountPrice":       1,
		"translation":         1,
		"minOrder":            1,
		"maxOrder":            1,
		"hasVariants":         1,
	}
	if len(projection) > 0 {
		proj = projection
	}

	cf := "META(a).id"
	arr := m.HandleProjection(&proj)
	arr = append(arr, "`variants`")
	arr = append(arr, "`branchStocks`") // append stocks for let branch stocks statement
	arr = append(arr, "`relatedProducts`")
	arr = append(arr, "`hasRelatedProducts`")

	// if there is branchIds passed, set as branch stocks filter
	branchFilter := ""
	bid, ok := filter["branchIds"].(string)
	if ok {
		branchFilter = " AND b.`branchId` = $branchId0"
		delete(filter, "branchIds")
	}

	where, values := m.HandleOperators(filter, 0)
	// include checking if there is stocks fetched, if there is none, do not return the product
	where = append(where, "ARRAY_COUNT(`branchStocks`) > 0")
	whereStmt := ""
	if len(where) > 0 {
		whereStmt = "WHERE " + strings.Join(where, " AND ")
	}
	if ok {
		values["branchId0"] = bid
	}
	variantsQuery := "" // need to always query variants to check if variants of a product was distributed to branch or not
	stocksQuery := "CASE WHEN ARRAY_COUNT(`variants`) > 0 THEN b.`variantId` IN `variants`[*]._id ELSE b.`variantId` IS MISSING END AND"
	// if searching
	if searchStr != "" {
		values["search0"] = strings.ToLower(searchStr)
		// check if there is variants with same sku
		// variantsQuery = "AND REGEXP_CONTAINS(LOWER(d.`sku`), $search0)" // transferred the search query for variants on main WHERE statement
		whereStmt += " AND (REGEXP_CONTAINS(LOWER(a.`name`), $search0) OR REGEXP_CONTAINS(LOWER(a.`sku`), $search0) OR ( ARRAY_COUNT(`variants`) > 0 AND ANY v IN `variants` SATISFIES REGEXP_CONTAINS(LOWER(v.`sku`), $search0) END ) )"
	} else if sku != "" { // if using barcode scanner
		values["sku0"] = strings.ToLower(sku)
		variantsQuery = "AND LOWER(d.`sku`) = $sku0"
		whereStmt += " AND (LOWER(a.`sku`) = $sku0 OR ARRAY_COUNT(`variants`) > 0)"
	}

	// there will be no branch price fetched if branch stock is INACTIVE
	priceStmt := "LET `branchPrice` = (SELECT c.`basePrice`, c.`price`, c.`tax`, c.`discountComputation`, c.`discountPrice`, c.`discountEligibility`, c.`maxOrder`, c.`minOrder`, c.`trackQuantity`, c.`lowStockLimit`, c.`status` from branch_prices as c WHERE c.`branchStockId` = META(b).id ORDER BY b.`updatedAt` DESC LIMIT 1 OFFSET 0)[0]"
	variantsStmt := "LET `variants` = (SELECT d.`_id`, d.`details`, d.`sku`, d.`detailsTranslation`, d.`imageId` FROM product_variants as d WHERE d.`productId` = " + cf + " " + variantsQuery + " ORDER BY d.`createdAt` ASC LIMIT 999 OFFSET 0)"
	stocksStmt := ", `branchStocks` = (SELECT b.`_id`, b.`variantId`, b.`totalRemaining`, b.`status`, `branchPrice` FROM branch_stocks as b " + priceStmt + " WHERE " + stocksQuery + " b.`productId` = " + cf + " " + branchFilter + " ORDER BY b.`updatedAt` DESC LIMIT 999 OFFSET 0)"
	relatedProductsStmt := ", `relatedProducts` = (SELECT META(e).id as `_id`, e.`productId`, e.`variantIds` FROM related_products as e  WHERE e.`referenceId` = " + cf + " ORDER BY b.`updatedAt` DESC LIMIT 999 OFFSET 0), `hasRelatedProducts` = ARRAY_COUNT(relatedProducts) > 0"

	sql := strings.Join(
		[]string{
			"SELECT", strings.Join(arr, ", "),
			"FROM",
			"products AS a",
			variantsStmt,
			stocksStmt,
			relatedProductsStmt,
			whereStmt,
		},
		" ",
	)

	if pagination != nil {
		sortMap := m.BsonMap{}
		page, limit, offset := m.GetPagination(pagination, &sortMap, nil) // get pagination
		orderBys := []string{}
		for k, v := range sortMap {
			if v == 1 {
				orderBys = append(orderBys, "a.`"+k+"` ASC")
			} else {
				orderBys = append(orderBys, "a.`"+k+"` DESC")
			}
		}
		sql += ` ORDER BY ` + strings.Join(orderBys, ", ") + ` LIMIT ` + fmt.Sprint(limit) + ` OFFSET ` + fmt.Sprint(offset) + `;` // append pagination

		// get totalCount first
		request := s.Request{
			Uri:    cfg.Services[module] + "/api/v1/" + module + "/raw-query",
			Method: "POST",
			Body: m.QueryData{
				CountField: cf,
				Values:     values,
				Raw: strings.Join(
					[]string{
						"SELECT COUNT(" + cf + ") as total",
						"FROM",
						"products AS a",
						variantsStmt,
						stocksStmt,
						whereStmt,
					},
					" ",
				),
			},
		}

		total := 0
		resp, err := request.Consume()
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

	return RawQuery(m.QueryData{
		Values: values,
		Raw:    sql,
	})
}

func (data *Product) AssignStocks(remap bool) {
	branchStocks := data.BranchStocks
	// process variants price and stocks if has variants
	if h.IsTrue(data.HasVariants) {
		// remap branch stocks to variantId: totalRemaining
		stocksMap := map[string]*bs.BranchStock{}
		priceMap := map[string]*bs.BranchPrice{}
		for i := range branchStocks {
			vid := branchStocks[i].VariantId
			stocksMap[vid] = &branchStocks[i]
			bp := branchStocks[i].BranchPrice
			if bp != nil {
				priceMap[vid] = bp
			}
		}
		variantsMap := map[string]*ProductVariant{}
		variants := data.Variants
		for j := range variants {
			ID := variants[j].ID.(string)

			// assign stocks for each first
			stocks := 0
			s := stocksMap[ID]
			// if status is INACTIVE, let stocks be zero to be not be able to add to cart
			if s != nil {
				stocks = *s.TotalRemaining
			}
			variants[j].Stocks = &stocks
			bp := priceMap[ID]
			if bp != nil {
				// reassign product data for each
				variants[j].BasePrice = bp.BasePrice
				variants[j].Tax = bp.Tax
				variants[j].Price = bp.Price
				variants[j].MaxOrder = bp.MaxOrder
				variants[j].Status = bp.Status
				variants[j].MinOrder = bp.MinOrder
				variants[j].TrackQuantity = bp.TrackQuantity
				if remap { // meaning not from GetVariants call
					variants[j].DiscountComputation = bp.DiscountComputation
					variants[j].DiscountPrice = bp.DiscountPrice
					variants[j].LowStockLimit = bp.LowStockLimit
				} // if from GetVariants call donot remap to not return unnecessary data anymore
			}

			variantsMap[ID] = &variants[j]
		}
		if remap {
			data.Variants = nil            // removed since map will be used instead
			data.VariantsMap = variantsMap // reassign as map instead
		} else {
			data.Variants = variants // reassign
		}
	} else {
		if len(branchStocks) > 0 {
			s := branchStocks[0]
			stocks := 0
			stocks = *s.TotalRemaining
			data.Stocks = &stocks
			bp := s.BranchPrice
			if bp != nil {
				data.TrackQuantity = bp.TrackQuantity
				data.LowStockLimit = bp.LowStockLimit
				data.MaxOrder = bp.MaxOrder
				data.MinOrder = bp.MinOrder
				data.Status = bp.Status
			}
		}
	}

	data.BranchStocks = nil // empty to not return anymore
}

func GetVariants(ID, branchId string) (*Product, int, error) {
	proj := m.BsonMap{
		"_id":         1,
		"hasVariants": 1,
	}

	filter := m.BsonMap{
		"_id": ID,
		// "status": "ACTIVE",
	}

	mi := "META(a).id"
	// there will be no branch price fetched if branch stock is INACTIVE
	priceStmt := "LET `branchPrice` = (SELECT c.`basePrice`, c.`price`, c.`tax`, c.`discountComputation`, c.`discountPrice`, c.`discountEligibility`, c.`maxOrder`, c.`minOrder`, c.`trackQuantity`, c.`lowStockLimit`, c.`status` from branch_prices as c WHERE c.`branchStockId` = META(b).id ORDER BY b.`updatedAt` DESC LIMIT 1 OFFSET 0)[0]"
	stocksStmt := "LET `branchStocks` = (SELECT b.`variantId`, b.`totalRemaining`, b.`status`, `branchPrice` FROM branch_stocks as b " + priceStmt + " WHERE b.`productId` = " + mi + " AND b.`branchId` = $branchId0 ORDER BY b.`updatedAt` DESC LIMIT 999 OFFSET 0)"
	attributesStmt := ", `attributes` = (SELECT c.`name`, c.`options`, c.`nameTranslation`, c.`optionsTranslation` FROM product_attributes as c WHERE c.`productId` = " + mi + " ORDER BY c.`createdAt` ASC LIMIT 99 OFFSET 0)"
	variantsStmt := ", `variants` = (SELECT d.`_id`, d.`details`, d.`sku`, d.`price`, d.`basePrice`, d.`tax`, d.`discountComputation`, d.`discountPrice`, d.`maxOrder`, d.`detailsTranslation`, d.`imageId` FROM product_variants as d WHERE d.`productId` = " + mi + " ORDER BY d.`createdAt` ASC LIMIT 999 OFFSET 0)"

	arr := m.HandleProjection(&proj)
	arr = append(arr, "`branchStocks`") // append stocks for let branch stocks statement
	arr = append(arr, "`variants`")     // append variants for let product variants statement
	arr = append(arr, "`attributes`")   // append variants for let product variants statement

	where, values := m.HandleOperators(filter, 0)
	// include checking if there is stocks fetched, if there is none, do not return the product
	where = append(where, "ARRAY_COUNT(`branchStocks`) > 0")
	whereStmt := ""
	if len(where) > 0 {
		whereStmt = "WHERE " + strings.Join(where, " AND ")
	}
	values["branchId0"] = branchId // add branchid filter value
	sql := strings.Join(
		[]string{
			"SELECT", strings.Join(arr, ", "),
			"FROM",
			"products AS a",
			stocksStmt,
			attributesStmt,
			variantsStmt,
			whereStmt,
		},
		" ",
	)

	response, err := RawQuery(m.QueryData{
		Values: values,
		Raw:    sql,
	})
	if err != nil {
		return nil, 500, err
	}

	temp, err := UnmarshalMany(response)
	if err != nil {
		return nil, 500, err
	}

	data := Product{}
	if len(temp) > 0 {
		data = temp[0]
	}

	// append variants images
	data.AppendVariantsImages()

	// append variants translations
	data.AppendVariantsTranslations()

	// process variants price and stocks if has variants
	data.AssignStocks(false)

	// check for inactive variants and remove the option if all variants with that option is inactive
	attributes := data.Attributes
	variants := data.Variants
	attributesMap := map[string]map[string]int{} // count all active
	for _, variant := range variants {
		for k, v := range variant.Details {
			if attributesMap[k] == nil {
				attributesMap[k] = map[string]int{}
			}
			if variant.Status == "ACTIVE" {
				attributesMap[k][v]++
			}
		}
	}

	// if there is an attribute.option with zero value, remove that option from the attribute
	newAttributes := []ProductAttribute{}
	newAttributesMap := map[string][]string{}
	attrbutesMap := map[string]ProductAttribute{} // for getting translations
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
		newAttributes = append(newAttributes, ProductAttribute{
			Name:               k,
			Options:            v,
			NameTranslation:    attrbutesMap[k].NameTranslation,
			OptionsTranslation: attrbutesMap[k].OptionsTranslation,
		})
	}

	return &Product{Attributes: newAttributes, Variants: variants}, 0, nil
}

func ListV2(filter Product, pagination *h.SortPagination) (data []Product, statusCode int, err error) {
	bm := h.StructToMap(filter, "json", true)

	// manipulate branchIds filter to be used as inner join filter as just string
	bid := ""
	branchIds := filter.BranchIds
	if len(branchIds) > 0 {
		bid = branchIds[0]
		bm["branchIds"] = bid
	}

	// get products first
	response, err := list(bm, nil, pagination)
	statusCode = response.StatusCode
	if err != nil {
		return data, statusCode, err
	}

	data, err = UnmarshalMany(response)
	if err != nil {
		return data, 500, err
	}

	withRelatedProducts := map[int]bool{} // for faster remapping
	allRpids := []string{}                // for getting all related products data all at once
	for i := range data {
		branchStocks := data[i].BranchStocks
		totalStocks := 0
		for _, bs := range branchStocks {
			totalStocks += *bs.TotalRemaining
		}
		data[i].Stocks = &totalStocks
		if h.IsTrue(data[i].HasVariants) {
			// if has variants, change sku to select option
			// data[i].Sku = "(select an option)"
		} else {
			// branchstocks will only have one element if no variants
			// update product data
			bp := branchStocks[0].BranchPrice
			if bp != nil {
				// data[i].BasePrice = bp.BasePrice
				// data[i].Tax = bp.Tax
				// data[i].Price = bp.Price
				// data[i].DiscountComputation = bp.DiscountComputation
				// data[i].DiscountPrice = bp.DiscountPrice
				// data[i].MaxOrder = bp.MaxOrder
				data[i].TrackQuantity = bp.TrackQuantity
			}
		}
		data[i].Variants = nil     // remove since not needed
		data[i].BranchStocks = nil // remove to not return anymore
		relatedProducts := data[i].RelatedProducts
		if h.IsTrue(data[i].HasRelatedProducts) {
			withRelatedProducts[i] = true
			// need to check if has stocks
			for _, rp := range relatedProducts {
				pid := rp.ProductId
				allRpids = append(allRpids, pid)
			}
		}
	}

	if len(allRpids) > 0 && bid != "" {
		arr, err := FindWithVariantsAndStocks(
			m.BsonMap{
				"_id":       m.BsonMap{"$in": allRpids},
				"branchIds": bid, // make use of branchIds filter instead to be used as branch stock filter, see p.list
				"status":    m.BsonMap{"$in": []string{"ACTIVE", "INACTIVE"}},
			},
			nil, // see product.list to see default projection
			&h.SortPagination{
				Limit: len(allRpids),
			},
		)
		if err == nil {
			productMap := map[string]*Product{}
			for i := range arr {
				arr[i].AssignStocks(true)
				productMap[arr[i].ID.(string)] = &arr[i]
			}
			for i := range withRelatedProducts {
				rps := data[i].RelatedProducts
				hasRelatedProduct := false
				for _, rp := range rps {
					prod := productMap[rp.ProductId]
					if prod != nil {
						if h.IsTrue(prod.HasVariants) {
							found := false
							for _, v := range rp.VariantIds {
								variant := prod.VariantsMap[v]
								if variant != nil {
									if (variant.Stocks != nil && *variant.Stocks > 0) && variant.Status == "ACTIVE" {
										hasRelatedProduct = true
										found = true
										break
									}
								}
							}
							if found { // if there is a variant available, break the loop already
								break
							}
						} else if (prod.Stocks != nil && *prod.Stocks > 0) && prod.Status == "ACTIVE" {
							hasRelatedProduct = true
							break
						}
					}
				}
				data[i].HasRelatedProducts = &hasRelatedProduct
				data[i].RelatedProducts = nil // remove to not return anymore
			}
		}
	}

	// update the count
	pagination.Count = len(data)

	AppendImages(&data)

	return data, statusCode, err
}

func AppendStocks(data []Product, branchId string, productIds []string) []Product {
	stocks, err := bs.FindManyByFilter(
		m.BsonMap{
			"branchId": branchId,
			"productId": m.BsonMap{
				"$in": productIds,
			},
			"status": "ACTIVE",
		},
		m.BsonMap{
			"productId":      1,
			"totalRemaining": 1,
		},
	)
	if err == nil {
		for i, p := range data {
			totalStocks := 0
			val := stocks[fmt.Sprint(p.ID)]
			for _, v := range val {
				totalStocks += v
			}
			data[i].Stocks = &totalStocks
		}
	}

	return data
}

func FindBySku(filter m.BsonMap) (data Product, statusCode int, err error) {
	projection := m.BsonMap{
		"_id": 1,
	}

	// get products first
	response, err := list(filter, projection, nil)
	statusCode = response.StatusCode
	if err != nil {
		return data, statusCode, err
	}

	arr, err := UnmarshalMany(response)
	if err != nil {
		return data, 500, err
	}

	if len(arr) > 0 {
		if len(arr) > 1 {
			return data, 409, errors.New("SKU409")
		} else {
			data = arr[0]
			variants := data.Variants
			if len(variants) > 0 { // meaning variant of a product matches the sku
				if len(variants) > 1 {
					return data, 409, errors.New("SKUVAR409") // if many variants matches the sku
				}
			}
			data.BranchStocks = nil
		}
	} else {
		return data, 404, errors.New("SKU404")
	}

	return data, 0, nil
}

func FindWithVariantsAndStocks(filter, projection m.BsonMap, pagination *h.SortPagination) (data []Product, err error) {
	response, err := list(filter, projection, pagination)
	if err != nil {
		return data, err
	}

	arr, err := UnmarshalMany(response)
	if err != nil {
		return data, err
	}

	return arr, err
}

func FindProductsWithCompleteData(branchId string, productIds []string, projection m.BsonMap) (data map[string]Product, err error) {
	// attach all product data
	arr, err := FindWithVariantsAndStocks(
		m.BsonMap{
			"_id":       m.BsonMap{"$in": productIds},
			"branchIds": branchId, // make use of branchIds filter instead to be used as branch stock filter, see p.list
			"status":    m.BsonMap{"$in": []string{"ACTIVE", "INACTIVE"}},
		},
		projection, // see product.list to see default projection
		&h.SortPagination{
			Limit: len(productIds),
		},
	)
	if err != nil {
		return data, err
	}

	// append images
	AppendImages(&arr)
	for i := range arr {
		// append variants images first
		arr[i].AppendVariantsImages()
		// append variants translations
		arr[i].AppendVariantsTranslations()
		// assign stocks to each product and its variants
		arr[i].AssignStocks(true)
	}

	// then turn to map[productId]product for faster reassigning to each cart item
	data = map[string]Product{}
	for i, product := range arr {
		data[fmt.Sprint(product.ID)] = arr[i]
	}

	return data, err
}

func GetVariantString(variants []ProductVariant) string {
	vname := []string{}
	if len(variants) > 0 {
		for k, v := range variants[0].Details {
			vname = append(vname, k+": "+v)
		}
	}

	return strings.Join(vname, ", ")
}

func GetVariantTranslation(variants []ProductVariant) map[string]string {
	vmap := map[string]string{}
	if len(variants) > 0 {
		for k, v := range variants[0].DetailsTranslation {
			vname := []string{}
			for k2, v2 := range v {
				vname = append(vname, k2+": "+v2)
			}
			vmap[k] = strings.Join(vname, ", ")
		}
	}

	return vmap
}
