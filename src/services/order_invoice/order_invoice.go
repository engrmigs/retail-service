package order_invoice

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"io"
	"log"
	"math"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-rod/rod/lib/proto"
	"github.com/kataras/iris/v12"
	"github.com/nfnt/resize"
	"golang.org/x/image/bmp"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"

	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
	hlp "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/helpers"
	b "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/branch"
	bs "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/branch_stock"
	ci "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/cart_item"
	cust "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/customer"
	dc "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/data_counter"
	dv "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/device"
	md "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/media"
	mn "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/menu"
	mci "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/menu_cart_item"
	opm "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/offline_payment_method"
	o "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/order"
	p "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/product"
	prj "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/project"
	qr "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/qr"
	u "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/user"
	z "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/zatca"
)

const (
	module            = "order-invoices"
	InvoiceDateLayout = "2006-01-02T15:04:05Z"
	MaxWidth          = 384
	Return            = 1
	Reprocess         = 2
	Debit             = "debit"
	Credit            = "credit"
	InvoicePrefix     = "INV"
	DebitPrefix       = "DBN"
	CreditPrefix      = "CDN"
)

type InvoiceAddress struct {
	Country      string `json:"country,omitempty"`
	Barangay     string `json:"barangay,omitempty"`
	City         string `json:"city,omitempty"`
	Province     string `json:"province,omitempty"`
	AddressLine1 string `json:"addressLine1,omitempty"`
	AddressLine2 string `json:"addressLine2,omitempty"`
	ZipCode      string `json:"zipCode,omitempty"`
	MobileNumber string `json:"mobileNumber,omitempty"`
	Email        string `json:"email,omitempty"`
	FirstName    string `json:"firstName,omitempty"`
	LastName     string `json:"lastName,omitempty"`
	Longitude    string `json:"longitude,omitempty"`
	Latitude     string `json:"latitude,omitempty"`
}

type BranchDetails struct {
	Name          string `json:"name,omitempty"`
	Location      string `json:"location,omitempty"`
	ContactNumber string `json:"contactNumber,omitempty"`
}

type InvoiceProductDetails struct {
	Quantity           float64           `json:"quantity,omitempty"`
	UnitPrice          float64           `json:"unitPrice,omitempty"`
	Price              float64           `json:"price,omitempty"`
	Tax                float64           `json:"tax,omitempty"`
	Discount           float64           `json:"discount,omitempty"`
	TotalPrice         float64           `json:"totalPrice,omitempty"`
	ProductName        string            `json:"productName,omitempty"`
	VariantName        string            `json:"variantName,omitempty"`
	Sku                string            `json:"sku,omitempty"`
	Description        string            `json:"description,omitempty"`
	ImageUrl           string            `json:"imageUrl,omitempty"`
	Returnable         *bool             `json:"returnable,omitempty"`
	ReturnDays         *int              `json:"returnDays,omitempty"`
	Translation        map[string]string `json:"translation,omitempty"`
	VariantTranslation map[string]string `json:"variantTranslation,omitempty"`

	// needed for return orders, need reference on creation of new order
	ProductId string                  `json:"productId,omitempty"`
	VariantId string                  `json:"variantId,omitempty"`
	Children  []InvoiceProductDetails `json:"children,omitempty"`

	// needed for displaying returned product data on view an order
	CreatedAt      *time.Time `json:"createdAt,omitempty"`
	TrackingNumber string     `json:"trackingNumber,omitempty"`

	SumPrice float64 `json:"sumPrice,omitempty"`

	// need for reprocess
	ChildrenMap       map[string]InvoiceProductDetails `json:"childrenMap,omitempty"`
	IsPriceUpdated    bool                             `json:"-"`
	IsQuantityUpdated bool                             `json:"-"`

	// for menus
	MenuId            string                  `json:"menuId,omitempty"`
	MenuName          string                  `json:"menuName,omitempty"`
	RecipeId          string                  `json:"recipeId,omitempty"`
	RecipeName        string                  `json:"recipeName,omitempty"`
	RecipeVariantName string                  `json:"recipeVariantName,omitempty"`
	CustomRecipes     []InvoiceProductDetails `json:"customRecipes,omitempty"`
	RelatedRecipes    []InvoiceProductDetails `json:"relatedRecipes,omitempty"`
}

type DiscountDetails struct {
	Name         string `json:"name,omitempty"`
	DiscountCode string `json:"discountCode,omitempty"`
}

type OrderInvoice struct {
	ID                   interface{}             `json:"_id,omitempty"`
	ProjectId            string                  `json:"projectId,omitempty" validate:"required"`
	BranchId             string                  `json:"branchId,omitempty" validate:"required"`
	OrderId              string                  `json:"orderId,omitempty" validate:"required"`
	TrackingNumber       string                  `json:"trackingNumber,omitempty" validate:"required"`
	ParentTrackingNumber string                  `json:"parentTrackingNumber,omitempty"`
	InvoiceType          string                  `json:"invoiceType,omitempty"`
	BilledTo             string                  `json:"billedTo,omitempty" validate:"required"`
	CustomerEmail        string                  `json:"customerEmail,omitempty" validate:"required"`
	PaymentMethod        string                  `json:"paymentMethod,omitempty" validate:"required"`
	Courier              string                  `json:"courier,omitempty" validate:"required"`
	BillingAddress       *InvoiceAddress         `json:"billingAddress,omitempty" validate:"required"`
	ShippingAddress      *InvoiceAddress         `json:"shippingAddress,omitempty"`
	BranchDetails        *BranchDetails          `json:"branchDetails,omitempty"`
	DiscountDetails      *DiscountDetails        `json:"discountDetails,omitempty"`
	Products             []InvoiceProductDetails `json:"products,omitempty" validate:"required"`
	TrackOrderUrl        string                  `json:"trackOrderUrl,omitempty"`
	SubTotal             float64                 `json:"subTotal,omitempty" validate:"required"`
	TaxAmount            float64                 `json:"taxAmount"`
	ShippingAmount       float64                 `json:"shippingAmount"`
	DiscountAmount       float64                 `json:"discountAmount"`
	TotalAmount          float64                 `json:"totalAmount,omitempty" validate:"required"`
	PaymentAmount        float64                 `json:"paymentAmount,omitempty"`
	Status               string                  `json:"status,omitempty" validate:"required"`
	CreatedAt            *time.Time              `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt            *time.Time              `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`

	// for receipt
	QrCode   string `json:"qrCode,omitempty"`
	FileUrl  string `json:"fileUrl,omitempty"`
	ImageUrl string `json:"imageUrl,omitempty"`

	// for tracking how much loyalty points used
	LoyaltyPoints float64 `json:"loyaltyPoints,omitempty"`
}

// need to be here to not loop import on order service
type ReturnReprocessPayload struct {
	UserId         string `json:"userId,omitempty"`
	SupervisorCode string `json:"supervisorCode,omitempty"`
	Password       string `json:"password,omitempty" `

	// return
	Products []InvoiceProductDetails `json:"products,omitempty"`
	Reason   string                  `json:"reason,omitempty"`

	// for reprocess
	ProductMap     map[string]InvoiceProductDetails `json:"productMap,omitempty" validate:"required"`
	PaymentType    string                           `json:"paymentType,omitempty" validate:"required"`
	PaymentId      string                           `json:"paymentId,omitempty" validate:"required"`
	PaymentAmount  float64                          `json:"paymentAmount,omitempty" validate:"required"`
	AdminNotes     string                           `json:"adminNotes,omitempty"`
	SplitPayment   []o.Payment                      `json:"splitPayment,omitempty"`
	InstallmentApp string                           `json:"installmentApp,omitempty"`
	ReferenceId    string                           `json:"referenceId,omitempty"`
	NoticeType     string                           `json:"noticeType,omitempty"` // debit or credit
}

// need to be here to not loop import on order service
type ReturnReprocessData struct {
	Order                       o.Order
	OrderedProducts             []InvoiceProductDetails
	ReturnedReprocessedProducts map[string]*InvoiceProductDetails
	Request                     ReturnReprocessPayload
	UserId                      string
	Token                       string
}

type InvoiceData struct {
	// request
	Products                    []InvoiceProductDetails `json:"products" validate:"required"`
	OrderInvoice                *OrderInvoice           `json:"orderInvoice" validate:"required"`
	User                        *u.Payload              `json:"user" validate:"required"`
	Project                     *prj.Project            `json:"project" validate:"required"`
	PaymentType                 string                  `json:"paymentType" validate:"required"`
	QrCode                      string                  `json:"qrCode" validate:"required"`
	ParentInvoiceTrackingNumber string                  `json:"parentInvoiceTrackingNumber"`
	Metadata                    *o.Metadata             `json:"metadata"`
	QrData                      []string                `json:"qrData"`

	// response
	Media struct {
		FileUrl  string `json:"fileUrl"`
		ImageUrl string `json:"imageUrl"`
	} `json:"media,omitempty"`
}

type ProcessInvoiceData struct {
	FirstName     string
	LastName      string
	BilledTo      string
	CustomerEmail string
	BranchDetails BranchDetails
	InvoiceId     interface{} // if to update invoice
}

func Copy(source interface{}, destination interface{}) {
	bytes, err := json.Marshal(source)
	if err != nil {
		return
	}
	err = json.Unmarshal(bytes, destination)
	if err != nil {
		return
	}
}

func UnmarshalResponse(response s.Response) (data OrderInvoice, err error) {
	bytes, err := json.Marshal(response.Data)
	if err != nil {
		return data, err
	}
	err = json.Unmarshal(bytes, &data)
	if err != nil {
		return data, err
	}

	return data, err
}

func UnmarshalMany(resp s.Response) (data []OrderInvoice, err error) {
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

func UnmarshalInvoiceData(response s.Response) (data InvoiceData, err error) {
	bytes, err := json.Marshal(response.Data)
	if err != nil {
		return data, err
	}
	err = json.Unmarshal(bytes, &data)
	if err != nil {
		return data, err
	}

	return data, err
}

func FindById(ID string) (data OrderInvoice, err error) {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/" + ID,
		Method: "GET",
	}
	res, err := request.Consume()

	if err != nil {
		return
	}

	return UnmarshalResponse(res)
}

func Raw(filter, projection m.BsonMap, pagination *h.SortPagination) (s.Response, error) {
	proj := m.BsonMap{
		"_id":      1,
		"products": 1,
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

func FindOne(filter, projection m.BsonMap) (data OrderInvoice, statusCode int, err error) {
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

func FindMany(filter, projection m.BsonMap, pagination *h.SortPagination) (data []OrderInvoice, statusCode int, err error) {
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

func List(filter, projection m.BsonMap, pagination *h.SortPagination) (data []OrderInvoice, statusCode int, err error) {
	return FindMany(filter, projection, pagination)
}

func (data *OrderInvoice) Insert() (err error) {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module,
		Method: "POST",
		Body:   *data,
	}
	res, err := request.Consume()
	if err != nil {
		return err
	}
	if res.StatusCode != iris.StatusOK {
		log.Printf("%s\n", res.Errors)
		return errors.New(res.Message)
	}

	*data, err = UnmarshalResponse(res)

	return err
}

func Update(ID string, data m.BsonMap) (err error) {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/" + ID,
		Method: "PUT",
		Body:   data,
	}
	_, err = request.Consume()
	if err != nil {
		return err
	}

	return err
}

func SetProduct(product p.Product, productId, variantId string, quantity float64) InvoiceProductDetails {
	basePrice := product.BasePrice
	priceTax := product.Tax / 100
	discountValue := product.DiscountComputation / 100 // will be set on CMS

	baseTax := (math.Round((basePrice*priceTax)*100) / 100)
	baseDiscount := (math.Round((basePrice*discountValue)*100) / 100)

	s := basePrice * quantity    // price
	t := baseTax * quantity      // tax amount
	d := baseDiscount * quantity // discount amount
	total := (s + t) - d

	// get image url
	url := ""
	images := product.Images
	if len(images) > 0 {
		url = images[0].ThumbUrl
	}

	return InvoiceProductDetails{
		ProductId:          productId,
		VariantId:          variantId,
		Quantity:           quantity,
		UnitPrice:          basePrice,
		Price:              basePrice + baseTax,
		Tax:                baseTax,
		Discount:           baseDiscount,
		TotalPrice:         total,
		ProductName:        product.Name,
		VariantName:        p.GetVariantString(product.Variants),
		Sku:                product.Sku,
		Description:        product.Description,
		ImageUrl:           url,
		Returnable:         product.Returnable,
		ReturnDays:         product.ReturnDays,
		Translation:        product.Translation,
		VariantTranslation: p.GetVariantTranslation(product.Variants),
	}
}

func GetInvoiceProducts(items []ci.CartItem) []InvoiceProductDetails {
	products := []InvoiceProductDetails{}
	bvar := false
	for _, i := range items {
		cip := i.Product
		if cip != nil {
			// calculate
			quantity := float64(*i.Quantity)

			prod := SetProduct(*cip, i.ProductId, i.VariantId, quantity)
			// if item has children, force not returnable
			children := i.Children
			if len(children) > 0 {
				prod.Returnable = &bvar
				prod.ReturnDays = nil
				prod.Children = GetInvoiceProducts(children)
			}
			products = append(products, prod) // append
		}
	}

	return products
}

func GetProcessInvoiceData(user cust.Payload, branch b.Branch) (data ProcessInvoiceData) {
	firstName := user.FirstName
	lastName := user.LastName
	billedTo := firstName + " " + lastName
	customerEmail := user.Email
	if billedTo == "Walk In Customer" || customerEmail == "" { // if walk in customer, set same with billed to
		customerEmail = billedTo
	}
	// prepare branch details
	cn, loc := "", ""
	contacts := branch.Contacts
	for _, c := range contacts {
		if *c.Primary {
			cn = c.ContactValue
		}
	}
	if cn == "" && len(contacts) > 0 { // if no primary, set the first one
		cn = contacts[0].ContactValue
	}
	address := branch.Address
	if address != nil {
		loc = address.GetLocationString()
	}
	branchDetails := BranchDetails{
		Name:          branch.Name,
		Location:      loc,
		ContactNumber: cn,
	}

	data.FirstName = firstName
	data.LastName = lastName
	data.BilledTo = billedTo
	data.CustomerEmail = customerEmail
	data.BranchDetails = branchDetails

	return data
}

func (data ProcessInvoiceData) GetProcessInvoice(products []InvoiceProductDetails, user cust.Payload, order o.Order, project prj.Project, mainCounter, deviceCounter float64) OrderInvoice {
	ID := data.InvoiceId
	methodName := order.MethodName
	if methodName == "" {
		methodName = o.PayLater
	}
	oi := OrderInvoice{
		BilledTo: data.BilledTo,
		BillingAddress: &InvoiceAddress{
			FirstName:    data.FirstName,
			LastName:     data.LastName,
			MobileNumber: user.MobileNumber,
		},
		BranchDetails:   &data.BranchDetails,
		BranchId:        order.BranchId,
		Courier:         "none",
		CustomerEmail:   data.CustomerEmail,
		DiscountAmount:  order.DiscountAmount,
		OrderId:         order.ID.(string),
		PaymentMethod:   methodName,
		Products:        products,
		ProjectId:       order.ProjectId,
		ShippingAddress: nil, // no shipping address
		DiscountDetails: nil, // TODO
		ShippingAmount:  order.ShippingAmount,
		Status:          order.AdminStatus,
		SubTotal:        order.SubTotal,
		TaxAmount:       order.TaxAmount,
		TotalAmount:     order.TotalAmount,
		PaymentAmount:   order.PaymentAmount,
		LoyaltyPoints:   order.LoyaltyPoints,
	}
	pitn := order.ParentInvoiceTrackingNumber
	suffix := strconv.FormatFloat(mainCounter-1, 'f', -1, 64) + "-" + strconv.FormatFloat(deviceCounter-1, 'f', -1, 64)
	if pitn != "" { // meaning reprocess
		nt := order.NoticeType
		switch nt {
		case Debit:
			oi.TrackingNumber = DebitPrefix + "-" + project.DebitNoticeInvoice
		case Credit:
			oi.TrackingNumber = CreditPrefix + "-" + project.CreditNoticeInvoice
		}
		oi.TrackingNumber += "-" + suffix
		oi.ParentTrackingNumber = pitn
		oi.InvoiceType = nt + "_notice"
	} else { // meaning normal checkour
		if ID == nil { // if not pay later transaction
			oi.TrackingNumber = InvoicePrefix + "-" + project.InvoiceNumber + "-" + suffix
		}
	}

	if ID == nil {
		err := oi.Insert()
		if err != nil {
			log.Println(err)
		}
	} else {
		// update instead
		err := Update(ID.(string), h.StructToMap(oi, "json", false))
		if err != nil {
			log.Println(err)
		}
	}

	return oi
}

func Process(items []ci.CartItem, order o.Order, user cust.Payload, branch b.Branch, project prj.Project, mainCounter, deviceCounter float64, ipds ...[]InvoiceProductDetails) OrderInvoice {
	ipd := GetProcessInvoiceData(user, branch)
	// prepare products
	var products []InvoiceProductDetails
	if len(ipds) > 0 {
		products = ipds[0]
	} else {
		products = GetInvoiceProducts(items)
	}

	return ipd.GetProcessInvoice(products, user, order, project, mainCounter, deviceCounter)
}

func (data ReturnReprocessData) Process(user u.Payload, process int) (o.Order, int, error) {
	order := data.Order
	orderedProducts := data.OrderedProducts
	returnedProducts := data.ReturnedReprocessedProducts
	request := data.Request
	noticeType := request.NoticeType

	// get project workflow first
	token := data.Token
	workflow := prj.GetProjectWorkflow(order.ProjectId, token)
	if workflow == nil {
		return order, 404, errors.New("WRKFLW404")
	}

	status := "returned"
	adminStatuses := workflow.AdminTranslations
	storefrontStatuses := workflow.StorefrontTranslations

	// prepare order
	oid := order.ID.(string)
	createdBy := data.UserId
	reason := request.Reason
	order.ParentId = oid
	order.ID = nil
	order.OrderDate = time.Now().Format("2006-01-02 15:04:05")
	order.CreatedBy = createdBy
	order.Reason = reason

	// create product quantity map to check if all items were returned:
	// if yes, change the original order status to order_complete_returned
	productQuantityMap := map[string]float64{}
	// create product map first for faster reassignment
	productMap := map[string]InvoiceProductDetails{}
	for _, prod := range orderedProducts {
		key := prod.GetKey()
		productMap[key] = prod
		productQuantityMap[key] = prod.Quantity
		if returnedProducts[key] != nil { // meaning product already returned
			productQuantityMap[key] = 0 // zero the quantity
		}
	}

	var err error
	switch process {
	case Return:
		order.TrackingNumber, err = o.GenerateTrackingNumberV2(dc.ReturnOrder, token)
		if err != nil {
			return order, 500, errors.New("TRKNUM500")
		}
		order.PaymentAmount = 0.0
	case Reprocess:
		status = "order_complete"
		order.TrackingNumber, err = o.GenerateTrackingNumberV2(dc.ReprocessOrder, token)
		if err != nil {
			return order, 500, errors.New("TRKNUM500")
		}
	default:
		order.TrackingNumber = ""
	}
	order.Status = status
	order.AdminStatus = adminStatuses[status]
	order.StorefrontStatus = storefrontStatuses[status]
	if process == Reprocess { // append indicator
		order.AdminStatus += " (Adjusted)"
		order.StorefrontStatus += " (Adjusted)"
	}

	// set new ordered products and invoice products
	newOrderedProducts := []o.ProductDetail{}
	newInvoiceProducts := []InvoiceProductDetails{}
	subTotal, taxtAmount, discountAmount, totalAmount := 0.0, 0.0, 0.0, 0.0 // for order amounts
	for _, product := range request.Products {
		quantity := product.Quantity
		q := int(quantity)
		pid := product.ProductId
		vid := product.VariantId
		key := product.GetKey()

		// prepare children
		newChildren := []o.ProductDetail{}
		children := product.Children
		childrenTotal := 0.0
		for _, child := range children {
			childrenTotal += child.TotalPrice
			newChildren = append(newChildren, o.ProductDetail{
				ProductId: child.ProductId,
				VariantId: child.VariantId,
				Quantity:  int(child.Quantity),
			})
		}

		// append as new order product
		newOrderedProducts = append(newOrderedProducts, o.ProductDetail{
			ProductId: pid,
			VariantId: vid,
			Quantity:  q,
			Children:  newChildren,
		})

		// if return or credit notice, reduce quanity also if quantity changed
		if process == Return || (noticeType == Credit && product.IsQuantityUpdated) {
			// decrease the quantity
			productQuantityMap[key] -= quantity
		}

		ip := productMap[key]
		basePrice, baseTax, baseDiscount := 0.0, 0.0, 0.0
		switch process {
		case Return:
			ip.IsQuantityUpdated = true // needed for moving stocks
			basePrice = ip.UnitPrice
			baseTax = ip.Tax
			baseDiscount = ip.Discount
		default:
			ip = product
			basePrice = product.UnitPrice
			baseTax = product.Tax
			baseDiscount = product.Discount
		}

		// calculate new invoice product
		s := (basePrice * quantity)  // base + total amount of children
		t := baseTax * quantity      // tax amount
		d := baseDiscount * quantity // discount amount
		total := (s + t) - d
		if process == Reprocess {
			total = product.TotalPrice
		}

		newInvoiceProducts = append(newInvoiceProducts, InvoiceProductDetails{
			Quantity:           quantity,
			UnitPrice:          basePrice,
			Price:              basePrice + baseTax,
			Tax:                baseTax,
			Discount:           baseDiscount,
			TotalPrice:         total,
			ProductName:        ip.ProductName,
			VariantName:        ip.VariantName,
			Sku:                ip.Sku,
			Description:        ip.Description,
			ImageUrl:           ip.ImageUrl,
			ProductId:          ip.ProductId,
			VariantId:          ip.VariantId,
			Returnable:         ip.Returnable,
			ReturnDays:         ip.ReturnDays,
			Translation:        ip.Translation,
			VariantTranslation: ip.VariantTranslation,
			Children:           children,
			IsQuantityUpdated:  ip.IsQuantityUpdated,
		})

		subTotal += s + childrenTotal
		taxtAmount += t
		discountAmount += d
		totalAmount += total + childrenTotal
	}
	order.ProductDetails = newOrderedProducts

	// set new amounts
	order.SubTotal = subTotal
	order.TaxAmount = taxtAmount
	order.ShippingAmount = 0.0
	order.DiscountAmount = discountAmount
	order.TotalAmount = totalAmount

	// remarshal to checkout order because of the omitempty of the original struct
	co := o.CheckoutOrder{}
	bytes, _ := json.Marshal(order)
	json.Unmarshal(bytes, &co)

	// insert
	mod := "orders"
	response, err := (s.Request{
		Uri:    cfg.Services[mod] + "/api/v1/" + mod,
		Method: "POST",
		Body:   co,
	}).Consume()

	if err != nil {
		return order, 500, err
	}

	pitn := order.ParentInvoiceTrackingNumber // store temporarily
	order, err = o.UnmarshalResponse(response)
	if err == nil && order.ID != nil {
		// process invoice
		var wg sync.WaitGroup
		billedTo := cust.Payload{}
		branch := b.Branch{}
		mainCounter := dc.DataCounter{}
		deviceCounter := dc.DataCounter{}
		project := prj.Project{}
		projectId := order.ProjectId

		wg.Add(1)
		go func(wg *sync.WaitGroup) {
			defer wg.Done()
			// get customer data
			billedTo, _ = cust.GetById(order.UserId)
		}(&wg)

		wg.Add(1)
		go func(wg *sync.WaitGroup) {
			defer wg.Done()

			// get branch data
			branch, _, _ = b.FindById(order.BranchId, token)
			branch.AttachBranchLinkedData(token)
		}(&wg)

		wg.Add(1)
		go func(wg *sync.WaitGroup) {
			defer wg.Done()

			// get data counter
			var model string
			switch process {
			case Return:
				model = dc.CreditNotice
			case Reprocess:
				switch noticeType {
				case Debit:
					model = dc.DebitNotice
				case Credit:
					model = dc.CreditNotice
				}
			}
			mainCounter, _ = dc.Get(token, model)
			deviceCounter, _ = dc.Get(token, model+o.Separator+user.DeviceId)
		}(&wg)

		wg.Add(1)
		go func(wg *sync.WaitGroup) {
			defer wg.Done()

			// get project data
			project, _ = prj.FindByIdAndToken(token, projectId)
			project.ClientAddress, _ = prj.GetAddress(projectId, token)
		}(&wg)

		wg.Wait()

		// generate invoice, qr and receipt
		order.ParentInvoiceTrackingNumber = pitn // reassign
		order.NoticeType = noticeType
		// insert: need to exclude from go routine to ensure that there will be order invoice after reprocessing
		invoice := Process(nil, order, billedTo, branch, project, mainCounter.Value, deviceCounter.Value, newInvoiceProducts)
		qr, err := invoice.GenerateQRCodeV2(user, []string{
			branch.Name,
			strconv.FormatFloat(project.VatNumber, 'f', -1, 64),
			invoice.CreatedAt.Format(InvoiceDateLayout),
			h.Format(totalAmount, true),
			h.Format(taxtAmount, true),
		})
		if err == nil {
			go func() {
				method, _ := opm.FindById(order.PaymentId)
				invoice.GenerateReceiptV2(user, project, order, "PURCHASE ("+strings.ToUpper(method.Name)+")", qr.Url)
			}()

			// generate and report to zatca
			go invoice.Report(user, billedTo.GetFullName(), branch, project)
		}

		// move stocks concurrently
		for _, i := range newInvoiceProducts {
			if i.IsQuantityUpdated {
				go func(item InvoiceProductDetails) {
					quantity := int(item.Quantity)
					bs.Move(bs.BranchStockMovement{
						BranchId:  order.BranchId,
						ProductId: item.ProductId,
						VariantId: item.VariantId,
						Movement:  &bs.Return,
						Quantity:  &quantity,
						Reference: order.ID.(string),
					})
				}(i)
			}
		}

		if process == Return {
			go func() {
				// check if all items were returned
				allItemsReturned := true
				for _, v := range productQuantityMap {
					if v != 0 { // if quantity is not zero, meaning there is item left,
						allItemsReturned = false // do not update original order
						break
					}
				}
				if allItemsReturned {
					status := "order_complete_returned"
					o.UpdateOrderStatus(oid, o.OrderStatusLog{
						Status:           status,
						AdminStatus:      adminStatuses[status],
						StorefrontStatus: storefrontStatuses[status],
						UpdatedBy:        createdBy,
						Reason:           reason,
					})
				}
			}()
		}
	}

	return order, 0, err
}

func ValidateReturnable(data InvoiceProductDetails, order o.Order) (allowed, isExpired bool) {
	// check if returnable
	returnable := data.Returnable
	returnDays := data.ReturnDays
	if returnable != nil && *returnable {
		// if set to returnable, check if still valid for return
		days := 0 // set default return days to zero
		if returnDays != nil {
			days = *returnDays
		}

		if !time.Now().After(order.CreatedAt.AddDate(0, 0, days)) {
			allowed = true // allowed to be returned and expired is false
		} else {
			isExpired = true // not allowed to be returned because expired
		}
	}

	return allowed, isExpired // default is false, false
}

func upload(b []byte, filename string, user u.Payload) (data md.Media, err error) {
	// create multipart form data request body
	body := bytes.NewBuffer(nil)
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile("file", filename)
	if err == nil {
		part.Write(b)
		media := md.Media{
			ProjectId: user.ProjectId,
			User:      user.ID,
		}
		branches := user.Branches
		if branches != nil {
			b, _ := json.Marshal(branches)
			json.Unmarshal(b, &media.Branches)
		}
		b, err := json.Marshal(media) // json encode
		if err != nil {
			return data, err
		}
		writer.WriteField("body", string(b))
		writer.Close()

		mod := "media"
		request := s.Request{
			Uri:         cfg.Services[mod] + "/api/v1/" + mod,
			Method:      "POST",
			ContentType: writer.FormDataContentType(),
			Body:        body,
			Standard:    true,
		}
		response, err := request.Consume()
		if err != nil {
			return data, err
		}

		if response.StatusCode != iris.StatusOK {
			err = errors.New(response.Message)
			return data, err
		}

		data.UnmarshalResponse(&response)
	} else {
		return data, err
	}

	return data, err
}

func (data OrderInvoice) GenerateQRCodeV2(user u.Payload, arr []string) (media md.Media, err error) {
	media, err = md.GenerateQRCode(InvoiceData{
		OrderInvoice: &data,
		User:         &user,
		QrData:       arr,
	})
	if err == nil {
		// update qrCode url of invoice
		Update(data.ID.(string), m.BsonMap{
			"qrCode": media.Url,
		})
	}

	return media, err
}

func (data OrderInvoice) GenerateQRCode(user u.Payload, arr []string) (media md.Media, err error) {
	content := []byte{}
	for i, a := range arr {
		b, _ := hex.DecodeString(fmt.Sprintf("%02x", i+1)) // hex ascii character
		content = append(content, b...)
		b, _ = hex.DecodeString(fmt.Sprintf("%02x", len(a))) // hex ascii character
		content = append(content, b...)
		content = append(content, []byte(a)...)
	}
	qrCode, err := qr.Encode(base64.StdEncoding.EncodeToString(content))
	if err == nil {
		media, err = upload(qrCode, data.TrackingNumber+"-qr.png", user)
		Update(data.ID.(string), m.BsonMap{
			"qrCode": media.Url,
		})
	}

	return media, err
}

func writeHTML(content string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, strings.TrimSpace(content))
	})
}

func GetProductsHtml(products []InvoiceProductDetails) (invoiceProducts, receiptProducts []string) {
	for _, p := range products {
		pn := p.ProductName
		vn := p.VariantName
		if vn != "" {
			vt := p.VariantTranslation
			vnSa := vt["sa"]
			if vnSa != "" {
				vnSa += "<br />"
			}
			vn = `<br /><i style="font-size: 14px;">` + vnSa + vn + `</i>`
		}
		up := o.FormatWithSar(p.UnitPrice, true)
		tp := o.FormatWithSar(p.TotalPrice, true)
		q := fmt.Sprint(p.Quantity)
		t := o.FormatWithSar(p.Tax, true)
		pt := p.Translation
		pnSa := pt["sa"]
		if pnSa != "" {
			pnSa += "<br />"
		}
		invoiceProducts = append(invoiceProducts, `
			<tr>
				<td width="210px" style="padding:10px 2px">
					`+pn+vn+`
				</td>
				<td width="105px" style="padding:10px 2px;">`+up+`</td>
				<td width="105px" style="padding:10px 2px; text-align:center">`+q+`</td>
				<td width="210px" style="padding:10px 2px; text-align:center">`+tp+`</td>
				<td width="105px" style="padding:10px 2px;">15%</td>
				<td width="105px" style="padding:10px 2px;">`+t+`</td>
			</tr>
		`)
		receiptProducts = append(receiptProducts, `
			<tr>
                <td style="text-align: center; padding: 5px;">`+q+`</td>
                <td style="text-align: center; padding: 5px;">`+o.FormatWithSar(p.Price, true)+`</td>
                <td style="text-align: left; padding: 10px 5px;" colspan="4">`+pnSa+pn+vn+`</td>
                <td style="text-align: center; padding: 5px;">`+tp+` </td>
            </tr>
		`)
	}
	return invoiceProducts, receiptProducts
}

func getHtmlData(product InvoiceProductDetails) []string {
	pn := product.ProductName
	vn := product.VariantName
	vt := product.VariantTranslation
	vnSa := vt["sa"]
	up := o.FormatWithSar(product.Price, true)

	// total all price including children
	ptp := product.TotalPrice
	for _, c := range product.Children {
		ptp += c.TotalPrice
	}

	tp := o.FormatWithSar(ptp, true)
	q := fmt.Sprint(product.Quantity)
	t := o.FormatWithSar(product.Tax, true)
	pt := product.Translation
	pnSa := pt["sa"]
	p := o.FormatWithSar(product.Price, true)

	return []string{pn, vn, up, tp, q, t, pnSa, vnSa, p}
}

func (data OrderInvoice) GenerateReceiptV2(user u.Payload, project prj.Project, order o.Order, paymentType, qrCode string) (err error) {
	user.Filter()
	project.Address = project.GetAddressString()

	mod := "generate"
	request := s.Request{
		Uri:    cfg.Services[mod] + "/api/v1/" + mod + "/invoice",
		Method: "POST",
		Body: InvoiceData{
			Products:                    data.Products,
			OrderInvoice:                &data,
			User:                        &user,
			Project:                     &project,
			PaymentType:                 paymentType,
			QrCode:                      qrCode,
			ParentInvoiceTrackingNumber: order.ParentInvoiceTrackingNumber,
			Metadata:                    order.Metadata,
		},
	}

	response, err := request.Consume()
	if err != nil {
		return err
	}

	if response.StatusCode != iris.StatusOK {
		err = errors.New(response.Message)
		return err
	}

	temp, err := UnmarshalInvoiceData(response)
	if err == nil {
		media := temp.Media
		// update file url of invoice
		Update(data.ID.(string), m.BsonMap{
			"fileUrl":  media.FileUrl,
			"imageUrl": media.ImageUrl,
		})
	}

	return err
}

func (data OrderInvoice) GenerateReceipt(user u.Payload, project prj.Project, order o.Order, paymentType, qrCode string) (media md.Media, err error) {
	user.Filter() // get user data by email
	// cashier := user.FirstName + " " + user.LastName

	spacerStr := `<br /><span style="font-size: 14px;">&nbsp;</span>`
	products := []string{}
	printProducts := []string{}
	for _, p := range data.Products {
		arr := getHtmlData(p)
		pn, vn, up, tp, q, t, pnSa, vnSa, pr := arr[0], arr[1], arr[2], arr[3], arr[4], arr[5], arr[6], arr[7], arr[8]
		if vn != "" {
			if vnSa != "" {
				vnSa += "<br />"
			}
			vn = `<br /><i style="font-size: 14px;">` + vnSa + vn + `</i>`
		}
		if pnSa != "" {
			pnSa += "<br />"
		}
		if pr == o.GetSarSymbol()+" 0.00" {
			pr = "&nbsp;" // empty if zero value: possible on debit notice
		}

		products = append(products, `
			<tr>
				<td width="210px" style="padding:10px 2px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis;">
					`+pn+vn+`
				</td>
				<td width="105px" style="padding:10px 2px;">`+up+`</td>
				<td width="105px" style="padding:10px 2px; text-align:center">`+q+`</td>
				<td width="210px" style="padding:10px 2px; text-align:center">`+tp+`</td>
				<td width="105px" style="padding:10px 2px;">15%</td>
				<td width="105px" style="padding:10px 2px;">`+t+`</td>
			</tr>
		`)

		spacer := ``
		if vn != "" {
			if vnSa != "" {
				// add new lines also on spacer
				spacer += spacerStr
				// add spacer also on total amount
				tp += spacerStr
				// add spacer also on price
				pr += spacerStr
			}
			// add new lines also on spacer
			spacer += spacerStr
			// add spacer also on total amount
			tp += spacerStr
			// add spacer also on price
			pr += spacerStr
		}
		if pnSa != "" {
			// add new lines also on spacer
			spacer += spacerStr
			// add spacer also on total amount
			tp += spacerStr
			// add spacer also on price
			pr += spacerStr
		}
		// append children data
		for _, c := range p.Children {
			arr := getHtmlData(c)
			pn2, vn2, _, tp2, _, _, pnSa2, vnSa2, pr2 := arr[0], arr[1], arr[2], arr[3], arr[4], arr[5], arr[6], arr[7], arr[8]
			if vn2 != "" { // if there is variant name
				if vnSa2 != "" { // if there is variant translation
					vnSa2 = ` (` + vnSa2 + `)`
				}
				vn2 = ` (` + vn2 + `)`
			}
			if pnSa2 != "" {
				pnSa2 = `&nbsp;&nbsp;` + pnSa2 // add space before the transalation
				if vnSa2 != "" {
					pnSa2 += vnSa2
				}
				pnSa2 += `<br />`
				// add new lines also on spacer
				spacer += spacerStr
				// add spacer also on total amount
				tp += spacerStr
				// add spacer also on price
				pr += spacerStr
			}
			pn2 = `+ ` + pn2 // add + sign before product name
			if vn2 != "" {
				pn2 += vn2
			}

			cn := `<span style="font-size: 14px;">` + pnSa2 + pn2 + `</span>`
			// append child name to vn which is the last appended string to item name
			vn += `<br />` + cn
			// append child price to p with prepended `+`` sign
			if pr2 == o.GetSarSymbol()+" 0.00" {
				pr2 = "&nbsp;" // empty if zero value
			} else {
				pr2 = "+ " + pr2
			}
			pr += `<br /><span style="font-size: 14px;">` + pr2 + `</span>`
			// update: do not append the total price of children on total column
			tp2 = "&nbsp;" // empty if zero value
			// append child total price to tp with prepended `+`` sign
			// if tp2 == o.GetSarSymbol()+" 0.00" {
			// 	tp2 = "&nbsp;" // empty if zero value
			// } else {
			// 	tp2 = "+ " + tp2
			// }
			tp += `<br /><span style="font-size: 14px;">` + tp2 + `</span>`
			// add new lines also on spacer
			spacer += spacerStr
		}

		printProducts = append(printProducts, `
			<tr>
                <td style="text-align: center; padding: 5px;">`+q+spacer+`</td>
                <td style="text-align: center; padding: 5px;" colspan="2">`+pr+`</td>
                <td style="text-align: left; padding: 10px 5px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis;" colspan="3">`+pnSa+pn+vn+`</td>
                <td style="text-align: right; padding: 5px;" colspan="2">`+tp+`</td>
            </tr>
		`)

	}
	nt := project.NameTranslation
	at := project.AddressTranslation
	company := project.CompanyName
	companySa := nt["sa"]
	if companySa != "" {
		companySa += "<br />"
	}
	registrationNumber := project.RegistrationNumber
	trackingNumber := data.TrackingNumber
	issueDate := data.CreatedAt.Format(time.DateTime)
	// issueDate2 := data.CreatedAt.Format("Jan 02, 2006 15:04:05")
	loc := project.GetAddressString()
	locSa := at["sa"]
	if locSa != "" {
		locSa += "<br />"
	}
	vatNumber := strconv.FormatFloat(project.VatNumber, 'f', -1, 64)
	talt := o.FormatWithSar(h.GetMonetaryValue(data.TotalAmount-data.TaxAmount), true)
	t := o.FormatWithSar(data.TaxAmount, true)
	ta := o.FormatWithSar(data.TotalAmount, true)
	points := data.LoyaltyPoints
	lp := o.FormatWithSar(points, true)
	if points > 0 {
		lp = `
				<tr>
					<td colspan="6" style="text-align: left; border-top: 1px dashed">
						<div style="margin: 10px 0px"><strong>LOYALTY POINTS (used)</strong></div>
					</td>
					<td colspan="2" style="text-align: right; border-top: 1px dashed">
						<div style="margin: 10px 0px">` + lp + `</div>
					</td>
				</tr>
			`
	} else {
		lp = ``
	}

	// for email
	email := httptest.NewServer(writeHTML(`
		<body>
			<div>
				<table style="border-collapse: collapse; font-family: Arial;" cellpadding="8">
					<thead>
						<tr>
							<th colspan="6"> فاتورة ضريبية مبسطة <br /><h2><strong>Simplified Tax Invoice</strong></h2></th>
						</tr>
						<tr>
							<th colspan="6" style="border-top: 1px solid black;"></th>
						</tr>
					</thead>
					<tbody>
						<tr>
							<td width="210px" style="padding-top:5px">Invoice Number:</td>
							<td width="210px" style="padding-top:5px" colspan="2">` + trackingNumber + `</td>
							<td width="210px" style="padding-top:5px">` + trackingNumber + `</td>
							<td width="210px" style="padding-top:5px" colspan="2">:رقم الفاتورة</td>
						</tr>
						<tr>
							<td width="210px">Payment Type:</td>
							<td width="210px" colspan="2">` + paymentType + `</td>
							<td width="210px">` + paymentType + `</td>
							<td width="210px" colspan="2">:نوع الدفع</td>
						</tr>
						<tr>
							<td width="210px">Invoice Issue Date:</td>
							<td width="210px" colspan="2">` + issueDate + `</td>
							<td width="210px">` + issueDate + `</td>
							<td width="210px" colspan="2">:تاريخ إصدار الفاتورة</td>
						</tr>
						<tr>
							<td width="210px">Company Name:</td>
							<td width="210px" colspan="2">` + company + `</td>
							<td width="210px">اتيون</td>
							<td width="210px" colspan="2">:اسم الشركة</td>
						</tr>
						<tr>
							<td width="210px">Registration Number:</td>
							<td width="210px" colspan="2">` + registrationNumber + `</td>
							<td width="210px">` + registrationNumber + `</td>
							<td width="210px" colspan="2">:رقم التسجيل</td>
						</tr>
						<tr>
							<td width="210px">Address:</td>
							<td width="210px" colspan="2">` + loc + `</td>
							<td width="210px">دستركة جده ۲۲ ٧٩٤٩ عبدالله أبا آل خيل آل خالديه</td>
							<td width="210px" colspan="2">:عنوان</td>
						</tr>
						<tr>
							<td width="210px" style="padding-bottom:15px">VAT Number:<br />` + vatNumber + `</td>
							<td width="210px" style="padding-bottom:15px" colspan="2"></td>
							<td width="210px" style="padding-bottom:15px"></td>
							<td width="210px" style="padding-bottom:15px" colspan="2">` + vatNumber + `: رقم ضريبة القيمة</td>
						</tr>
						<tr style="background: #494858; color: white">
							<td width="210px">
								<div style="padding: 2px">Nature of goods or services السلع أو الخدمات</div>
							</td>
							<td width="105px">Unit Price <br /> الوحدة سعر</td>
							<td width="105px">Quantity <br />كمية</td>
							<td width="210px">
								<div style="padding: 3px">Items Subtotal(Including VAT) المجموع الفرعي البند (متضمناً ضريبة القيمة
									المضافة)</div>
							</td>
							<td width="105px">VAT% <br />سبة ضريبة القيمة المضافة</td>
							<td width="105px">VAT Amount قيمة الضريبة</td>
						</tr>
						` + strings.Join(products, "\n") + `
						<tr>
							<td colspan="6" style="padding: 10px 0px;border-bottom: 1px solid black"></td>
						</tr>

						<tr>
							<td colspan="2" width="305px">Total Taxable Amount (Excluding VAT)</td>
							<td colspan="2" width="305px" style="text-align:center">إجمالي المبلغ الخاضع للضريبة (باستثناء ضريبة
								القيمة المضافة)</td>
							<td colspan="2" width="305px" style="text-align:center">` + talt + `</td>
						</tr>
						<tr>
							<td colspan="2" width="305px">Total VAT</td>
							<td colspan="2" width="305px" style="text-align:center">إجمالي ضريبة القيمة المضافة</td>
							<td colspan="2" width="305px" style="text-align:center">` + t + `</td>
						</tr>
						<tr>
							<td colspan="2" width="305px">Total Amount Due</td>
							<td colspan="2" width="305px" style="text-align:center">إجمالي المبلغ المستحق</td>
							<td colspan="2" width="305px" style="text-align:center">` + ta + `</td>
						</tr>
						<tr>
							<td colspan="6" style="padding: 10px 0px;border-bottom: 1px solid black"></td>
						</tr>
						<tr>
							<td colspan="6" style="padding: 20px 0px; text-align:center">
								<div style="margin: 0 auto;height: 120px;
								width: 120px;"><img src="` + qrCode + `" height=120/></div>
							</td>
						</tr>
					</tbody>
				</table>
			</div>
		</body>
	`))
	defer email.Close()

	var buf []byte
	page := cfg.Browser.MustPage(email.URL).MustWaitLoad() // wait for elements to load
	pdf, _ := page.PDF(&proto.PagePrintToPDF{
		PrintBackground: true,
	})
	buf, _ = io.ReadAll(pdf)
	defer page.Close()

	media, err = upload(buf, trackingNumber+".pdf", user)
	if err == nil {
		// update file url of invoice
		Update(data.ID.(string), m.BsonMap{
			"fileUrl": media.Url,
		})
	}

	// process print receipt
	// method, _ := opm.FindById(order.PaymentId)
	// methodName := strings.ToLower(method.Name)
	// total := order.TotalAmount
	// change := h.GetMonetaryValue(order.PaymentAmount - total)
	// if change < 0 {
	// 	change = 0
	// }
	// totalCash, totalCard := 0.0, 0.0
	// switch methodName {
	// case o.Cash:
	// 	totalCash = order.PaymentAmount
	// case o.CardPayment:
	// 	totalCard = order.PaymentAmount
	// case o.SplitPayment:
	// 	metadata := order.Metadata
	// 	if metadata != nil {
	// 		splitPayment := metadata.SplitPayment
	// 		if len(splitPayment) > 0 && !o.NoPayment[order.Status] {
	// 			for _, s := range splitPayment {
	// 				totalCash += s.Cash
	// 				card := s.CardPayment
	// 				if card != nil {
	// 					totalCard += o.StringToFloat(card.TransactionAmount)
	// 				}
	// 			}
	// 		}
	// 	}
	// }

	// amounts := ""

	// if totalCash > 0 {
	// 	amounts += `
	// 		<tr>
	// 			<td colspan="4" style="text-align: left">Cash</td>
	// 			<td colspan="4" style="text-align: right">` + o.FormatWithSar(totalCash, true) + `</td>
	// 		</tr>
	// 	`
	// }

	// if totalCard > 0 {
	// 	amounts += `
	// 		<tr>
	// 			<td colspan="4" style="text-align: left">Card</td>
	// 			<td colspan="4" style="text-align: right">` + o.FormatWithSar(totalCard, true) + `</td>
	// 		</tr>
	// 	`
	// }

	// amounts += `
	// 	<tr>
	// 		<td colspan="4" style="text-align: left">Change</td>
	// 		<td colspan="4" style="text-align: right">` + o.FormatWithSar(change, true) + `</td>
	// 	</tr>
	// `

	trackStr :=
		`<tr>
			<td style="text-align: center; border-right: 1px solid black; font-weight: bold;" colspan="4">رقم
				الفاتـــــــــورة<br />Invoice Number <br />` + trackingNumber + `
			</td>
			<td style="text-align: center; font-weight: bold;" colspan="4">
				التاريخ والوقت<br />Date and Time<br />` + issueDate + `
			</td>
		</tr>`
	pitn := order.ParentInvoiceTrackingNumber
	if pitn != "" { // meaning debit notice
		trackStr =
			`<tr>
				<td style="text-align: center; border-right: 1px solid black; font-weight: bold;" colspan="4">رقم
					الفاتـــــــــورة<br />Invoice Number <br />` + pitn + `
				</td>
				<td style="text-align: center; font-weight: bold;" colspan="4">رقم
					الفاتـــــــــورة<br />Debit Notice No. <br />` + trackingNumber + `
				</td>
			</tr>
			<tr>
				<td style="text-align: center; font-weight: bold;" colspan="8">
					التاريخ والوقت<br />Date and Time<br />` + issueDate + `
				</td>
			</tr>`
	}
	// for printing
	print := httptest.NewServer(writeHTML(`
		<body style="width: 384px; margin:0; padding: 0;">
			<table style="table-layout: fixed; width: 384px; max-width: 384px; padding: 2px; font-size: 16px; font-family: 'Arial';">
				<thead>
					<tr>
						<td style="text-align: center" colspan="8">
							<img alt="ateon" style="margin-top: 10px" height="80" width="90" src="` + hlp.GetProjectLogo(project) + `"/>
						</td>
					</tr>
					<tr>
						<td style="text-align: center; font-weight: bold;" colspan="8">
							<h1>` + companySa + strings.ToUpper(company) + `</h1>
						</td>
					</tr>
					<tr>
						<td style="text-align: center" colspan="8">
							` + locSa + loc + `
						</td>
					</tr>
					<tr>
						<td colspan="8" style="height: 5px"> </td>
					</tr>
					<tr>
						<td style="text-align: center; border-right: 1px solid black;" colspan="4">
							رقم السجل التجاري<br />Registration No <br />` + registrationNumber + `
						</td>
						<td style="text-align: center" colspan="4">
							رقم ضريبة القيمة المضافة <br />VAT Reg. Number<br />` + vatNumber + `
						</td>
					</tr>
					<tr>
						<td colspan="8" style="height: 5px"> </td>
					</tr>
					<tr>
						<td style="text-align: center" colspan="8">
							<h2> فاتــــــورة ضريبية مبسطــة<br />Simplified Tax Invoice</h2>
						</td>
					</tr>
					` + trackStr + `
					<tr>
						<td colspan="8" style="height: 10px"> </td>
					</tr>
				</thead>
				<tbody>
					<tr>
						<td style="border-top: 1px dashed black; border-bottom: 1px solid black; text-align: center;">
							<strong>الكمية<br />QTY</strong>
						</td>
						<td style="border-top: 1px dashed black; border-bottom: 1px solid black; text-align: center;" colspan="2">
							<strong>السعر<br />Price</strong>
						</td>
						<td style="border-top: 1px dashed black; border-bottom: 1px solid black; text-align: left;" colspan="3">
							<strong>المنتج<br />ITEM</strong>
						</td>
						<td style="border-top: 1px dashed black; border-bottom: 1px solid black; text-align: right;" colspan="2">
							<strong>المجموع<br />TOTAL</strong>
						</td>
					</tr>
					` + strings.Join(printProducts, "\n") + lp + `
					<tr>
						<td colspan="6" style="text-align: left; border-top: 1px dashed">
							<div style="margin: 10px 0px"><strong>(الإجمالي (بدون ضريبة القيمة المضافة <br />TOTAL (Excluding
									VAT)</strong></div>
						</td>
						<td colspan="2" style="text-align: right; border-top: 1px dashed">
							<div style="margin: 10px 0px">` + talt + `</div>
						</td>
					</tr>
					<tr>
						<td colspan="6" style="text-align: left; border-top: 1px dashed">
							<div style="margin: 10px 0px"><strong>VAT - ضريبة القيمة المضافة <br /></strong></div>
						</td>
						<td colspan="2" style="text-align: right; border-top: 1px dashed">` + t + `</td>
					</tr>
					<tr>
						<td colspan="6" style="text-align: left; border-top: 1px dashed; border-bottom: 1px dashed">
							<div style="margin: 10px 0px"><strong>TOTAL - الإجمالي</strong></div>
						</td>
						<td colspan="2" style="text-align: right; border-top: 1px dashed;  border-bottom: 1px dashed">` + ta + `</td>
					</tr>
					<tr>
						<td colspan="8" style="text-align: center">
							<div style="margin: 0 auto; margin-top: 20px; margin-bottom: 20px; width: 170px; height: 170px">
								<img alt="ateon" src="` + qrCode + `" width="170" />
							</div>
						</td>
					</tr>
					<tr>
						<td colspan="8" style="text-align: center">
							يعد هذا بمثابة إثبات الدفع الخاص بك <br />شكرا، نرجو زيارتكم مرة أخرى.<br />
							THIS SERVES AS YOUR PROOF OF PAYMENT. <br />THANK YOU COME AGAIN.
						</td>
					</tr>
				</tbody>
			</table>
		</body>
	`))
	defer print.Close()

	var buf2 []byte
	page2 := cfg.Browser.MustPage(print.URL).MustWaitLoad()                 // wait for elements to load
	page2.SetViewport(&proto.EmulationSetDeviceMetricsOverride{Width: 399}) // adjust viewport for screenshot
	buf2 = page2.MustScrollScreenshot()
	defer page2.Close()

	// encode as bitmap for printing
	img, err := png.Decode(bytes.NewReader(buf2))
	if err != nil {
		return media, err
	}

	if img.Bounds().Dx() > MaxWidth {
		img = resize.Resize(MaxWidth, 0, img, resize.Lanczos3)
	}

	out := new(bytes.Buffer)
	err = bmp.Encode(out, img)
	if err != nil {
		return media, err
	}

	media, err = upload(out.Bytes(), trackingNumber+".bmp", user)
	if err == nil {
		// update image url of invoice
		Update(data.ID.(string), m.BsonMap{
			"imageUrl": media.Url,
		})
	}

	return media, err
}

func (data OrderInvoice) GetImageBytes() ([]byte, error) {
	client := &http.Client{}
	request, err := http.NewRequest("GET", data.ImageUrl, nil)

	if err != nil {
		return nil, err
	}

	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	return io.ReadAll(response.Body)
}

func (data *InvoiceProductDetails) ComputeProductTotalPrice() {
	tp := data.TotalPrice
	for _, c := range data.Children {
		tp += c.TotalPrice
	}
	data.SumPrice = tp
}

func GetReceiptProducts(items []ci.CartItem) []InvoiceProductDetails {
	products := []InvoiceProductDetails{}
	for _, i := range items {
		cip := i.Product
		if cip != nil {
			// calculate
			quantity := float64(*i.Quantity)

			// append only needed data
			prod := SetProduct(*cip, i.ProductId, i.VariantId, quantity)
			pd := InvoiceProductDetails{
				Quantity:           prod.Quantity,
				ProductId:          prod.ProductId,
				VariantId:          prod.VariantId,
				ProductName:        prod.ProductName,
				VariantName:        prod.VariantName,
				Sku:                prod.Sku,
				TotalPrice:         prod.TotalPrice,
				Price:              prod.Price,
				Translation:        prod.Translation,
				VariantTranslation: prod.VariantTranslation,
				Children:           GetReceiptProducts(i.Children),
			}
			pd.ComputeProductTotalPrice()
			products = append(products, pd)
		}
	}

	return products
}

func (data InvoiceProductDetails) GetKey() string {
	arr := []string{
		data.ProductId,
		data.VariantId,
	}
	for _, c := range data.Children {
		arr = append(arr, c.ProductId)
		arr = append(arr, c.VariantId)
	}

	return strings.Join(arr, o.Separator)
}

func GetInvoiceRecipes(items []mn.Recipe, quantity float64, includeAll bool) []InvoiceProductDetails {
	ipds := []InvoiceProductDetails{}
	for _, i := range items {
		// append only needed data
		price := i.Price
		ipd := InvoiceProductDetails{
			RecipeId:          i.ID.(string),
			VariantId:         i.VariantId,
			RecipeName:        i.Name,
			RecipeVariantName: p.GetVariantString([]p.ProductVariant{{Details: i.Details}}),
			Price:             price,
			TotalPrice:        h.GetMonetaryValue(price * quantity),
			Translation:       i.Translation,
		}
		if includeAll {
			ipd.Quantity = quantity
			ipd.Tax = i.Tax             // this is now computed on cart ComputeMenuSummary
			ipd.UnitPrice = i.BasePrice // this is now computed on cart ComputeMenuSummary
			ipd.Price = price
			// get image url
			url := ""
			image := i.Image
			if image != nil {
				url = image.ThumbUrl
			}
			ipd.ImageUrl = url
		}
		ipds = append(ipds, ipd)
	}

	return ipds
}

func GetInvoiceMenus(items []mci.MenuCartItem, includeAll bool) []InvoiceProductDetails {
	products := []InvoiceProductDetails{}
	for _, i := range items {
		menu := i.Menu
		if menu != nil {
			// calculate
			quantity := float64(h.Int(i.Quantity))
			// append only needed data
			ipd := InvoiceProductDetails{
				Quantity:       quantity,
				MenuId:         menu.ID.(string),
				MenuName:       menu.Name,
				Sku:            menu.Sku,
				TotalPrice:     i.TotalPrice,
				Price:          menu.Price,
				CustomRecipes:  GetInvoiceRecipes(i.CustomRecipes, quantity, includeAll),
				RelatedRecipes: GetInvoiceRecipes(i.RelatedRecipes, quantity, includeAll),
				Translation:    menu.Translation,
			}
			if includeAll {
				ipd.UnitPrice = menu.BasePrice
				ipd.Tax = menu.Tax
				ipd.Discount = menu.DiscountComputation
				ipd.Description = menu.Description
				url := ""
				image := menu.Image
				if image != nil {
					url = image.ThumbUrl
				}
				ipd.ImageUrl = url
			}
			temp := InvoiceProductDetails{}
			h.Copy(ipd, &temp)
			temp.Remap()
			ipd.SumPrice = temp.SumPrice
			products = append(products, ipd)
		}
	}

	return products
}

func ProcessMenu(items []mci.MenuCartItem, order o.Order, user cust.Payload, branch b.Branch, project prj.Project, mainCounter, deviceCounter float64, ipds ...[]InvoiceProductDetails) OrderInvoice {
	ipd := GetProcessInvoiceData(user, branch)
	// prepare products
	var products []InvoiceProductDetails
	if len(ipds) > 0 {
		products = ipds[0]
	} else {
		products = GetInvoiceMenus(items, true)
	}

	return ipd.GetProcessInvoice(products, user, order, project, mainCounter, deviceCounter)
}

func (data *InvoiceProductDetails) Remap() {
	rrcps := data.RelatedRecipes
	for j := range rrcps {
		rrcps[j].ProductName = rrcps[j].RecipeName
		rrcps[j].VariantName = rrcps[j].RecipeVariantName
	}
	crcps := data.CustomRecipes
	for j := range crcps {
		crcps[j].ProductName = crcps[j].RecipeName
		crcps[j].VariantName = crcps[j].RecipeVariantName
	}
	data.ProductName = data.MenuName
	data.Children = append(crcps, rrcps...)
	data.ComputeProductTotalPrice()

	data.RelatedRecipes = nil
	data.CustomRecipes = nil
}

func Remap(data []InvoiceProductDetails) []InvoiceProductDetails {
	for i := range data {
		data[i].Remap()
	}

	return data
}

func (data OrderInvoice) Report(user u.Payload, customer string, branch b.Branch, project prj.Project) {
	deviceId := user.DeviceId
	if deviceId != "" { // meaning zatca enabled
		address := branch.Address
		items := []z.InvoiceItem{}
		for _, item := range data.Products {
			unitPrice := item.UnitPrice
			items = append(items, z.InvoiceItem{
				Name:      item.ProductName,
				Quantity:  item.Quantity,
				Price:     unitPrice,
				TaxAmount: h.GetMonetaryValue(item.Price - unitPrice),
			})
			for _, child := range item.Children {
				price := child.Price
				if price > 0 { // do not append if free
					unitPrice := child.UnitPrice
					items = append(items, z.InvoiceItem{
						Name:      child.ProductName,
						Quantity:  child.Quantity,
						Price:     unitPrice,
						TaxAmount: h.GetMonetaryValue(price - unitPrice),
					})
				}
			}
		}

		// check if debit or credit notice
		trackingNumber := data.TrackingNumber
		invoiceTypeCode := "388"
		if strings.HasPrefix(trackingNumber, DebitPrefix) {
			invoiceTypeCode = "383"
		}
		if strings.HasPrefix(trackingNumber, CreditPrefix) {
			invoiceTypeCode = "381"
		}

		paymentMeansCode := "10" // default: will need to check payment method?

		zatcaData := z.Data{
			Device: dv.Device{ID: deviceId},
			SimplifiedInvoice: z.SimplifiedInvoice{
				InvoiceId:          trackingNumber,
				InvoiceTypeCode:    invoiceTypeCode,
				BillingReferenceId: data.ParentTrackingNumber,
				PaymentMeansCode:   paymentMeansCode,
				SupplierName:       project.Name,
				VATNumber:          strconv.FormatFloat(project.VatNumber, 'f', -1, 64),
				TIN:                branch.TIN,
				CustomerName:       customer,
				Items:              items,
				Address: z.Address{
					City:                address.City.CityMunicipalityDescription,
					Country:             z.Country{Code: "SA"},
					StreetName:          address.StreetName,
					BuildingNumber:      address.BuildingNumber,
					CitySubdivisionName: address.CitySubdivisionName,
					PostalZone:          address.ZipCode,
				},
			},
		}

		zatcaData.Report()
	}
}
