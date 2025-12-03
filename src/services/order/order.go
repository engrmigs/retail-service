package order

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/kataras/iris/v12"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"

	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
	hlp "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/helpers"
	c "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/cart"
	ci "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/cart_item"
	dc "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/data_counter"
	ko "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/kitchen_order"
	mn "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/menu"
	mci "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/menu_cart_item"
	ot "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/order_type"
	prj "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/project"
	t "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/table"
	u "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/user"
)

const (
	module                = "orders"
	CardPaymentDateLayout = "02012006"
	TrackingNumberLength  = 16
	Draft                 = "draft"
	Separator             = ":"
	Installment           = "installment"
	Cash                  = "cash"
	CardPayment           = "card payment"
	SplitPayment          = "split payment"
	NewOrder              = "new_order"
	PaymentReceived       = "payment_received"
	Preparing             = "preparing"
	Delayed               = "delayed"
	OrderServed           = "order_served"
	PickedUp              = "picked_up"
	PaymentPrior          = "Payment Prior to Processing"
	PayLater              = "Pay later"
	OrderComplete         = "order_complete"
)

var TransactionsStatus = map[string]bool{
	OrderComplete:            true,
	"cancelled_seller":       true,
	"cancelled_seller_draft": true,
	"draft":                  true,
	PaymentReceived:          true,
	"new_order":              true,
	"preparing":              true,
	"delayed":                true,
	"ready_to_serve":         true,
	"order_served":           true,
	"pack_order":             true,
	"ready_for_pick_up":      true,
	"picked_up":              true,
}

var ReturnsStatus = map[string]bool{
	"returned":                true,
	"refunded":                true,
	"cancelled_seller_refund": true,
	"refunded_replaced":       true,
}

var Completed = map[string]bool{
	OrderComplete:             true,
	"order_complete_returned": true,
}

var ForRefund = map[string]bool{
	"cancelled_seller": true,
	"returned":         true,
}

var NoPayment = map[string]bool{
	"returned":          true, // same order entity
	"refunded":          true, // same order entity
	"refunded_replaced": true,
	"draft":             true,
}

var Refunded = map[string]bool{
	"refunded":                true,
	"cancelled_seller_refund": true,
}

var Incomplete = map[string]bool{
	"draft":                  true,
	"cancelled_seller_draft": true,
}

var RestaurantWorkflow = map[string]bool{
	"dine-in":   true,
	"take-away": true,
	"delivery":  true,
}

var AcceptedInitialStatus = map[string]bool{
	PaymentReceived: true,
	NewOrder:        true,
	Draft:           true,
}

var ProhibitedNextStatus = map[string]bool{
	PaymentReceived: true,
	OrderComplete:   true,
}

var UnpaidStatuses = []string{NewOrder, Draft}

type ReturnData struct {
	TotalPrice     float64    `json:"totalPrice,omitempty"`
	Quantity       float64    `json:"quantity,omitempty"`
	Date           *time.Time `json:"date,omitempty"`
	TrackingNumber string     `json:"trackingNumber,omitempty"`
}

type ProductDetail struct {
	ProductId string `json:"productId,omitempty"`
	VariantId string `json:"variantId,omitempty"`
	Quantity  int    `json:"quantity,omitempty"`

	Children         []ProductDetail `json:"children,omitempty"`
	RelatedProductId string          `json:"relatedProductId,omitempty"`

	// for view orders
	TotalPrice         float64           `json:"totalPrice,omitempty"`
	ProductName        string            `json:"productName,omitempty"`
	VariantName        string            `json:"variantName,omitempty"`
	Sku                string            `json:"sku,omitempty"`
	ImageUrl           string            `json:"imageUrl,omitempty"`
	Returnable         *bool             `json:"returnable,omitempty"`
	Reprocessable      *bool             `json:"reprocessable,omitempty"`
	Translation        map[string]string `json:"translation,omitempty"`
	VariantTranslation map[string]string `json:"variantTranslation,omitempty"`
	ReturnData         *ReturnData       `json:"returnData,omitempty"`
	Price              float64           `json:"price,omitempty"`
	SumPrice           float64           `json:"sumPrice,omitempty"`
	Status             string            `json:"status,omitempty"`

	// for menus
	MenuId         string          `json:"menuId,omitempty"`
	RecipeId       string          `json:"recipeId,omitempty"`
	RelatedRecipes []ProductDetail `json:"relatedRecipes,omitempty"`
	CustomRecipes  []ProductDetail `json:"customRecipes,omitempty"`
}

type Order struct {
	ID                     interface{}     `json:"_id,omitempty"`
	ParentId               string          `json:"parentId,omitempty"`
	ProjectId              string          `json:"projectId,omitempty" validate:"required"`
	BranchId               string          `json:"branchId,omitempty"`
	UserId                 string          `json:"userId,omitempty"`
	ShippingCourierId      string          `json:"shippingCourierId,omitempty"`
	ShippingLocationCostId string          `json:"shippingLocationCostId,omitempty"`
	DiscountId             string          `json:"discountId,omitempty"`
	FulfillmentType        string          `json:"fulfillmentType,omitempty" validate:"required"`
	PaymentType            string          `json:"paymentType,omitempty" validate:"required"`
	ServiceType            string          `json:"serviceType,omitempty"`
	TrackingNumber         string          `json:"trackingNumber,omitempty"`
	ShippingNumber         string          `json:"shippingNumber,omitempty"`
	TransactionNumber      string          `json:"transactionNumber,omitempty"`
	InvoiceId              string          `json:"invoiceId,omitempty"`
	PaymentId              string          `json:"paymentId,omitempty"`
	PaymentAmount          float64         `json:"paymentAmount,omitempty"`
	AdminStatus            string          `json:"adminStatus,omitempty" validate:"required"`
	Status                 string          `json:"status,omitempty" validate:"required"`
	StorefrontStatus       string          `json:"storefrontStatus,omitempty" validate:"required"`
	Reason                 string          `json:"reason,omitempty"`
	AdminNotes             string          `json:"adminNotes,omitempty"`
	ShipmentDate           *time.Time      `json:"shipmentDate,omitempty"`
	DeliveryDate           *time.Time      `json:"deliveryDate,omitempty"`
	ReceivedDate           *time.Time      `json:"receivedDate,omitempty"`
	OrderDate              string          `json:"orderDate,omitempty"`
	ProductDetails         []ProductDetail `json:"productDetails,omitempty" validate:"required"`
	MenuDetails            interface{}     `json:"menuDetails,omitempty"`
	EstPrepTime            string          `json:"estPrepTime,omitempty"`
	EstPrepTimeMetric      string          `json:"estPrepTimeMetric,omitempty"`
	ShippingAddressId      string          `json:"shippingAddressId,omitempty"`
	BillingAddressId       string          `json:"billingAddressId,omitempty"`
	SubTotal               float64         `json:"subTotal,omitempty" validate:"required"`
	TaxAmount              float64         `json:"taxAmount,omitempty" validate:"required"`
	ShippingAmount         float64         `json:"shippingAmount,omitempty" validate:"required"`
	DiscountAmount         float64         `json:"discountAmount,omitempty" validate:"required"`
	TotalAmount            float64         `json:"totalAmount,omitempty" validate:"required"`
	CreatedBy              string          `json:"createdBy,omitempty"`
	Metadata               *Metadata       `json:"metadata,omitempty"`
	UpdatedBy              string          `json:"updatedBy,omitempty"`
	CreatedAt              *time.Time      `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt              *time.Time      `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`

	StatusLogs []OrderStatusLog `json:"statusLogs,omitempty"`
	Workflow   string           `json:"workflow,omitempty"`

	// for refund
	CardNumber     string        `json:"cardNumber,omitempty"`
	Date           string        `json:"date,omitempty"`
	SplitPayment   []interface{} `json:"splitPayment,omitempty"`
	RefundedAmount float64       `json:"refundedAmount,omitempty"`

	// for view order
	ProductReplacement  []ProductDetail `json:"productReplacement,omitempty"`
	UnavailableProducts []ProductDetail `json:"unavailableProducts,omitempty"`
	Table               *t.Table        `json:"table,omitempty"`
	OrderType           *ot.OrderType   `json:"orderType,omitempty"`

	// for card transaction display
	CardType string `json:"cardType,omitempty"`
	Source   string `json:"source,omitempty"`

	// for tracking how much loyalty points used
	LoyaltyPoints float64 `json:"loyaltyPoints,omitempty"`

	// for reprocess
	ParentInvoiceTrackingNumber string `json:"-"`
	NoticeType                  string `json:"-"`

	// for generation of invoice
	MethodName string `json:"-"`

	// for listing
	IsPaid *bool `json:"isPaid,omitempty"`
}

// need separate struct for checkout without omitempty
type CheckoutOrder struct {
	ID               interface{}     `json:"_id,omitempty"`
	ParentId         string          `json:"parentId,omitempty"`
	ProjectId        string          `json:"projectId" validate:"required"`
	BranchId         string          `json:"branchId" validate:"required"`
	UserId           string          `json:"userId" validate:"required" url:"userId"`
	TrackingNumber   string          `json:"trackingNumber,omitempty"`
	FulfillmentType  string          `json:"fulfillmentType" validate:"required"`
	PaymentType      string          `json:"paymentType" validate:"required"`
	PaymentId        string          `json:"paymentId" validate:"required" url:"paymentId"`
	PaymentAmount    float64         `json:"paymentAmount" validate:"required"`
	AdminStatus      string          `json:"adminStatus"`
	StorefrontStatus string          `json:"storefrontStatus"`
	Status           string          `json:"status" validate:"required"`
	ProductDetails   []ProductDetail `json:"productDetails" validate:"required"`
	SubTotal         float64         `json:"subTotal" validate:"required"`
	TaxAmount        float64         `json:"taxAmount"`
	ShippingAmount   float64         `json:"shippingAmount"`
	DiscountId       string          `json:"discountId"`
	DiscountAmount   float64         `json:"discountAmount"`
	TotalAmount      float64         `json:"totalAmount" validate:"required"`
	CreatedBy        string          `json:"createdBy" validate:"required"`
	UpdatedBy        string          `json:"updatedBy,omitempty"`
	OrderDate        string          `json:"orderDate,omitempty"`
	Reason           string          `json:"reason,omitempty"`
	AdminNotes       string          `json:"adminNotes,omitempty"`
	Metadata         *Metadata       `json:"metadata,omitempty"`
	LoyaltyPoints    float64         `json:"loyaltyPoints,omitempty" url:"loyaltyPoints"`

	SplitPayment   []Payment `json:"splitPayment,omitempty"`
	InstallmentApp string    `json:"installmentApp,omitempty"`
	ReferenceId    string    `json:"referenceId,omitempty"`

	// for referencing the status workflow
	Workflow string `json:"workflow,omitempty"`

	// for kitchen orders
	OrderTypeId string `json:"orderTypeId,omitempty"`
	TableId     string `json:"tableId,omitempty"`
	WaiterId    string `json:"waiterId,omitempty"`
}

type Payment struct {
	Card        string        `json:"card,omitempty"`
	Cash        float64       `json:"cash,omitempty"`
	CardPayment *TerminalData `json:"cardPayment,omitempty"`
	CardRefund  *TerminalData `json:"cardRefund,omitempty"`
}

type ComputedCart struct {
	Total ComputedValues `json:"total,omitempty"`
}

type ComputedValues struct {
	Discount float64 `json:"discount,omitempty"`
	SubTotal float64 `json:"subTotal,omitempty"`
	Tax      float64 `json:"tax,omitempty"`
	Total    float64 `json:"total,omitempty"`
}

type EmailPayload struct {
	EmailType string `json:"emailType,omitempty" validate:"required"`
	Email     string `json:"email,omitempty" validate:"required"`
	CartId    string `json:"cartId,omitempty"`
	OrderId   string `json:"orderId,omitempty"`
	BranchId  string `json:"branchId,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

type SmsPayload struct {
	MobileNumber string `json:"mobileNumber,omitempty" validate:"required"`
	OrderId      string `json:"orderId,omitempty"`
}

type ComputeProductPayload struct {
	CartId    string `json:"cartId,omitempty" validate:"required"`
	BranchId  string `json:"branchId,omitempty" validate:"required"`
	ProjectId string `json:"projectId,omitempty" validate:"required"`
}

type OrderProducts struct {
	ID                 string            `json:"_id,omitempty"`
	MediaIDS           []string          `json:"mediaIDs,omitempty"`
	Name               string            `json:"name"`
	VariantName        string            `json:"variantName"`
	Sku                string            `json:"sku"`
	Tax                float64           `json:"tax"`
	BasePrice          float64           `json:"basePrice"`
	Price              float64           `json:"price"`
	Quantity           int               `json:"quantity"`
	TotalPrice         float64           `json:"totalPrice"`
	ImageUrl           string            `json:"imageUrl"`
	Translation        map[string]string `json:"translation,omitempty"`
	VariantTranslation map[string]string `json:"variantTranslation,omitempty"`
	Children           []OrderProducts   `json:"children,omitempty"`
}

type OrderStatusLog struct {
	ID               interface{} `json:"_id,omitempty"`
	OrderId          string      `json:"orderId,omitempty" validate:"required"`
	AdminStatus      string      `json:"adminStatus,omitempty" validate:"required"`
	StorefrontStatus string      `json:"storefrontStatus,omitempty" validate:"required"`
	Status           string      `json:"status,omitempty" validate:"required"`
	Reason           string      `json:"reason,omitempty"`
	UpdatedBy        string      `json:"updatedBy,omitempty" validate:"required"`
	CreatedAt        *time.Time  `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt        *time.Time  `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
}

type TerminalData struct {
	Date              string `json:"date,omitempty"`
	TransactionType   string `json:"transactionType,omitempty"`
	ResponseCode      string `json:"responseCode,omitempty"`
	ECRType           string `json:"ecrType,omitempty"`
	ECRReceiptNumber  string `json:"ecrReceiptNumber,omitempty"`
	TransactionAmount string `json:"transactionAmount,omitempty"`
	CardNumber        string `json:"cardNumber,omitempty"`
	CardExpiry        string `json:"cardExpiry,omitempty"`
	CardType          string `json:"cardType,omitempty"`
	ApprovalNumber    string `json:"approvalNumber,omitempty"`
	TransactionDate   string `json:"transactionDate,omitempty"`
	TransactionTime   string `json:"transactionTime,omitempty"`
	TransactionNumber string `json:"transactionNumber,omitempty"`
	TerminalId        string `json:"terminalId,omitempty"`
	Source            string `json:"source,omitempty"`
	NearPayRrn        string `json:"nearPayRrn,omitempty"`
	Stan              string `json:"stan,omitempty"`

	// for refund
	ID string `json:"_id,omitempty"`

	// for split payment
	TotalAmount float64 `json:"totalAmount,omitempty"`
}

type Metadata struct {
	CardPayment        *TerminalData    `json:"cardPayment,omitempty"`
	CardRefund         *TerminalData    `json:"cardRefund,omitempty"`
	SplitPayment       []Payment        `json:"splitPayment,omitempty"`
	ProductReplacement []OrderProducts  `json:"productReplacement,omitempty"`
	Installment        *TerminalData    `json:"installment,omitempty"`
	InstallmentRefund  *TerminalData    `json:"installmentRefund,omitempty"`
	KitchenOrder       *ko.KitchenOrder `json:"kitchenOrder,omitempty"`
}

// need to be here to not loop import on order service
type OrderStatusPayload struct {
	Password        string          `json:"password,omitempty"`
	Reason          string          `json:"reason,omitempty"`
	AdminNotes      string          `json:"adminNotes,omitempty"`
	SplitRefund     []Payment       `json:"splitRefund,omitempty"`
	ImmediateCancel *bool           `json:"immediateCancel,omitempty"`
	Products        []ProductDetail `json:"products,omitempty"`
}

type OrderStatusData struct {
	Order
	Request   OrderStatusPayload
	UserId    string
	ProjectId string
	Token     string
	Workflow  *prj.Workflow
}

type LogOrderDiscount struct {
	ID           interface{} `json:"_id,omitempty"`
	DiscountCode string      `json:"discountCode,omitempty"`
	OrderId      string      `json:"orderId,omitempty" validate:"required"`
	DiscountId   string      `json:"discountId,omitempty" validate:"required"`
	UserId       string      `json:"userId,omitempty"`
	CreatedAt    *time.Time  `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt    *time.Time  `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
}

func Raw(filter, projection m.BsonMap, pagination *h.SortPagination) (s.Response, error) {
	proj := m.BsonMap{
		"_id": 1,
		// "projectId":      1,
		// "branchId":       1,
		"trackingNumber": 1,
		"orderDate":      1,
		"status":         1,
		"adminStatus":    1,
		"totalAmount":    1,
		"paymentId":      1,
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

func FindOne(filter, projection m.BsonMap) (data Order, statusCode int, err error) {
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

func FindById(ctx iris.Context, ID string) (data Order, err error) {
	request := s.Request{
		Header: s.Header{Authorization: ctx.GetHeader("Authorization"), XFids: ctx.GetHeader("x-fids")},
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/" + ID,
		Method: "GET",
	}
	res, err := request.Consume()

	if err != nil {
		return
	}
	data.UnmarshalResponse(&res)
	return data, nil
}

func FindMany(filter, projection m.BsonMap, pagination *h.SortPagination) (data []Order, meta *h.SortPagination, statusCode int, err error) {
	response, err := Raw(filter, projection, pagination)
	if err != nil {
		return data, pagination, statusCode, err
	}

	statusCode = response.StatusCode
	if statusCode == 200 {
		data, meta, err = UnmarshalMany(response)
	}

	return data, meta, statusCode, err
}

func UnmarshalMany(resp s.Response) (data []Order, meta *h.SortPagination, err error) {
	meta = resp.Meta
	bytes, err := json.Marshal(resp.Data)
	if err != nil {
		return data, meta, err
	}
	err = json.Unmarshal(bytes, &data)
	if err != nil {
		return data, meta, err
	}
	return data, meta, nil
}

func UnmarshalArray(arr *[]Order, response *s.Response) error {
	bytes, err := json.Marshal(response.Data)
	if err != nil {
		return err
	}
	err = json.Unmarshal(bytes, arr)
	if err != nil {
		return err
	}
	return nil
}

func (data *Order) UnmarshalResponse(response *s.Response) (err error) {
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

func UnmarshalResponse(response s.Response) (data Order, err error) {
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

func StringToFloat(str string) float64 {
	if str != "" {
		str = strings.TrimLeft(str, "0")
		if s, err := strconv.ParseFloat(str, 64); err == nil {
			return s / 100
		}
	}

	return 0.00
}

func FormatWithSar(n float64, isMoney bool) string {
	return GetSarSymbol() + " " + h.Format(n, isMoney)
}

// func Format(n float64, isMoney bool) string {
// 	s := fmt.Sprint(h.GetMonetaryValue(n))
// 	if n > 999 {
// 		// need to remove decimal first before passing to h.MoneyFormat
// 		floored := math.Floor(n)
// 		dec := h.GetMonetaryValue(n - floored)

// 		s = strings.TrimPrefix(h.MoneyFormat(floored), "P")
// 		if dec > 0 {
// 			s += strings.TrimPrefix(fmt.Sprint(dec), "0") // since the value is decimal, it starts with 0.xx so need to trim the 0
// 		}
// 	}

// 	if isMoney {
// 		i := strings.Index(s, ".")
// 		if i == -1 {
// 			s += ".00"
// 		} else {
// 			dec := s[i:]
// 			if len(dec) == 2 {
// 				// menaing only one decimal place
// 				s += "0"
// 			}
// 		}
// 	}

// 	return s
// }

func AddLeftPadding(str, padStr string, strLen int) string {
	if strLen < 0 { // if -1 means don't pad
		return str
	}
	if len(str) >= strLen {
		return str[:strLen] // truncate to the specified length
	} else {
		for len(str) < strLen {
			str = padStr + str // add padstr before value
		}
	}
	return str
}

func GetTransactionAmount(amount float64) string {
	return AddLeftPadding(strings.ReplaceAll(h.Format(h.GetMonetaryValue(amount), true), ".", ""), "0", 12)
}

func GetTerminalData(s string) *TerminalData {
	data := TerminalData{}
	arr := strings.Split(s, "|")
	if len(arr) >= 14 {
		data = TerminalData{
			Date:              time.Now().Format(CardPaymentDateLayout),
			TransactionType:   arr[1],
			ResponseCode:      arr[2],
			ECRType:           arr[3],
			ECRReceiptNumber:  arr[4],
			TransactionAmount: arr[5],
			CardNumber:        arr[6],
			CardExpiry:        arr[7],
			CardType:          arr[8],
			ApprovalNumber:    arr[9],
			TransactionDate:   arr[10],
			TransactionTime:   arr[11],
			TransactionNumber: arr[12],
			TerminalId:        arr[13],
		}
	}
	if len(arr) >= 15 {
		data.Source = arr[14]
	}
	if len(arr) >= 16 {
		data.NearPayRrn = arr[15]
	}
	if len(arr) >= 243 {
		ecrIdData := arr[242]
		if len(ecrIdData) >= 46 {
			data.TerminalId = ecrIdData[19:35]
			data.Stan = ecrIdData[39:45]
		}
	}

	return &data
}

func GetInstallmentData(data TerminalData) *TerminalData {
	return &TerminalData{
		ID:                data.ID,
		Date:              data.Date,
		CardType:          data.CardType,          // Tamara
		CardNumber:        data.CardNumber,        // phone_number
		TransactionType:   data.TransactionType,   // PAY_BY_INSTALMENTS
		ApprovalNumber:    data.ApprovalNumber,    // 4: number of installments
		TransactionNumber: data.TransactionNumber, // tamara order_id or refund_id
		TransactionAmount: data.TransactionAmount, // amount
	}
}

func GetSimpleData(data TerminalData) *TerminalData {
	transactionNumber := data.TransactionNumber
	nprrn := data.NearPayRrn
	if nprrn != "" {
		transactionNumber = nprrn // reset to the shorter transaction number
	}
	return &TerminalData{
		ID:                data.ID,
		Date:              data.Date,
		CardType:          data.CardType,
		CardNumber:        data.CardNumber,
		ApprovalNumber:    data.ApprovalNumber,
		TransactionNumber: transactionNumber,
		TransactionAmount: data.TransactionAmount,
	}
}

func GetReferenceNumber(data TerminalData) string {
	return data.CardNumber + "|" + data.TransactionNumber
}

func getOrderProductDetails(items []ci.CartItem) (products []ProductDetail) {
	for _, i := range items {
		products = append(products, ProductDetail{
			ProductId:        i.ProductId,
			Quantity:         *i.Quantity,
			VariantId:        i.VariantId, // does not support product variants; PAAU-848: must support variants
			RelatedProductId: i.RelatedProductId,
			Children:         getOrderProductDetails(i.Children),
		})
	}
	return products
}

func getOrderMenuDetails(items []mci.MenuCartItem) (products []ProductDetail) {
	for _, i := range items {
		quantity := h.Int(i.Quantity)
		crcps := []ProductDetail{}
		for _, rcp := range i.CustomRecipes {
			crcps = append(crcps, ProductDetail{
				RecipeId:  rcp.ID.(string),
				VariantId: rcp.VariantId,
				Quantity:  quantity,
			})
		}
		rrcps := []ProductDetail{}
		for _, rcp := range i.RelatedRecipes {
			rrcps = append(rrcps, ProductDetail{
				RecipeId:  rcp.ID.(string),
				VariantId: rcp.VariantId,
				Quantity:  quantity,
			})
		}
		products = append(products, ProductDetail{
			MenuId:         i.MenuId,
			Quantity:       quantity,
			CustomRecipes:  crcps,
			RelatedRecipes: rrcps,
		})
	}
	return products
}

func (data *CheckoutOrder) SetCheckoutPayload(cart c.Cart, token string) string {
	isDraft := false // for flagging if to add again
	var err error
	// set checkout payload
	if data.Status == Draft {
		isDraft = true
		if data.PaymentId == "" { // need to fill in value first to be saved as draft
			data.PaymentId = Draft
		}
		if data.PaymentType == "" { // need to fill in value first to be saved as draft
			data.PaymentType = Draft
		}
		if data.PaymentAmount == 0.0 { // need to fill in value first to be saved as draft
			data.PaymentAmount = 1.0
		}
		if data.ID == nil {
			data.TrackingNumber, err = GenerateTrackingNumberV2(dc.DraftOrder, token) // assign tracking number
			if err != nil {
				return "TRKNUM500"
			}
		}
	} else {
		data.TrackingNumber, err = GenerateTrackingNumberV2(dc.Order, token) // assign tracking number
		if err != nil {
			return "TRKNUM500"
		}
	}
	data.FulfillmentType = "pick up"
	if data.Status == NewOrder {
		data.PaymentId = NewOrder
		data.PaymentAmount = 1.0
		data.PaymentType = PayLater
		data.FulfillmentType = strings.ToLower(PayLater)
	}

	// set productDetails
	citems := cart.Items
	if len(citems) > 0 {
		cart.RemapItems()
		data.ProductDetails = getOrderProductDetails(cart.Items)
	}

	// set menuDetails
	mcitems := cart.MenuItems
	if len(mcitems) > 0 {
		data.ProductDetails = getOrderMenuDetails(cart.MenuItems)
	}

	// set amounts
	summary := cart.Summary
	if summary == nil {
		return "CRT400"
	}
	if summary.TaxableSales == 0 && !isDraft {
		return "CRT409"
	}

	data.SubTotal = summary.TaxableSales
	data.TaxAmount = summary.TaxAmount
	data.ShippingAmount = 0.0
	data.DiscountAmount = summary.Discount
	data.TotalAmount = summary.TotalAmount

	return ""
}

func SetSearchPayload(search string, filter Order) m.BsonMap {
	searchRegex := m.BsonMap{"$regex": search, "$options": "si"}

	structFilters := h.StructToMap(filter, "json", true, true)
	startDateFilter := m.BsonMap{}
	endDateFilter := m.BsonMap{}

	branchIds := strings.Split(filter.BranchId, "|")
	if len(branchIds) > 1 {
		structFilters["branchId"] = m.BsonMap{"$in": branchIds}
	}

	statuses := strings.Split(filter.Status, "|")
	if len(statuses) > 1 {
		structFilters["status"] = m.BsonMap{"$in": statuses}
	}

	adminStatuses := strings.Split(filter.AdminStatus, "|")
	if len(adminStatuses) > 1 {
		structFilters["adminStatus"] = m.BsonMap{"$in": adminStatuses}
	}

	orderDates := strings.Split(filter.OrderDate, "|")
	if len(orderDates) > 1 {
		// parse dates
		start, _ := time.Parse(time.RFC3339, orderDates[0]+"T00:00:00Z")
		end, _ := time.Parse(time.RFC3339, orderDates[1]+"T23:59:59Z")
		startDateFilter["orderDate"] = m.BsonMap{"$gte": start.Format("2006-01-02 15:04:05")}
		endDateFilter["orderDate"] = m.BsonMap{"$lte": end.Format("2006-01-02 15:04:05")}
		// remove orderDate in structFilters
		delete(structFilters, "orderDate")
	}

	baseCondition := m.BsonMap{
		"$or": []m.BsonMap{
			{"trackingNumber": searchRegex},
			{"adminStatus": searchRegex},
		},
	}
	if search == "" {
		baseCondition = m.BsonMap{} // empty
	}

	searchFilters := m.BsonMap{
		"$and": []m.BsonMap{
			baseCondition,
			structFilters,
			startDateFilter,
			endDateFilter,
		},
	}

	return searchFilters
}

func (data *CheckoutOrder) CheckoutRequest() s.Request {
	return s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module,
		Method: "POST",
		Body:   *data,
	}
}

func (data CheckoutOrder) UpdateRequest() s.Request {
	ID := data.ID.(string)
	data.ID = nil
	return s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/" + ID,
		Method: "PUT",
		Body:   data,
	}
}

func (data *ComputeProductPayload) Unmarshal(d *EmailPayload) error {
	bytes, err := json.Marshal(d)
	if err != nil {
		return err
	}
	err = json.Unmarshal(bytes, data)
	if err != nil {
		return err
	}
	return nil
}

func GetSarSymbol() string {
	url := "https://alhamrani-pos-dev.oss-ap-southeast-6.aliyuncs.com/sar_symbol.png"
	switch os.Getenv("env") {
	case "staging":
		url = "https://au-pos.oss-ap-southeast-6.aliyuncs.com/sar_symbol.png"
	case "prod":
		url = "https://au-pos-prod.oss-me-central-1.aliyuncs.com/sar_symbol.png"
	}

	return `<img alt="SAR" src="` + url + `" style="height:14px;" />`
}

func GetProductsHtml(details []OrderProducts) string {
	str := ""
	for i := range details {
		// bp :=  p.Sprintf("%d", number.Decimal(details[i].BasePrice))
		// ptp := p.Sprintf("%d", number.Decimal(details[i].TotalPrice))

		vn := details[i].VariantName
		if vn != "" {
			vn = "<br />Product Description<br /><i>" + vn + "</i>"
		} else {
			vn = "<br /><br />"
		}

		pr := FormatWithSar(h.GetMonetaryValue(details[i].Price), true)
		tp := details[i].TotalPrice

		children := details[i].Children
		if len(children) > 0 {
			pr += "<br /><br />" // need to allot spaces for prices of add ons
			for _, child := range children {
				pn2 := "<br />+ " + child.Name
				vn2 := child.VariantName
				if vn2 != "" {
					pn2 += " (" + vn2 + ")"
				}
				vn += pn2
				cpr := child.Price
				pr += "<br />"
				if cpr > 0 {
					pr += "+ " + FormatWithSar(h.GetMonetaryValue(child.Price), true)
				}
				tp += child.TotalPrice
			}
		}

		str += "<tr style=\"border-bottom: 1px solid #EEF2F5\">"
		str += "<td style=\"padding: 5px;\"><img src=\"" + details[i].ImageUrl + "\" alt=\"product_logo\" style=\"height:100px;width:100px;margin: 5px 0px\"></td>"
		str += "<td style=\"padding: 5px;\"><b>" + details[i].Name + "</b>" + vn + "</td>"
		str += "<td style=\"padding: 5px; text-align: center;\" colspan=\"2\">" + fmt.Sprint(details[i].Quantity) + "</td>"
		str += "<td style=\"padding: 5px;\"></td>"
		str += "<td style=\"padding: 5px; text-align: center;\">" + pr + "</td>"
		str += "<td style=\"padding: 5px; text-align: right;\">" + FormatWithSar(h.GetMonetaryValue(tp), true) + "</td>"
		str += "</tr>"
	}
	return str
}

func SendEmailCartReceipt(cart c.Cart, name string, email string) {
	// set project params to get default settings
	params := hlp.GetParams(prj.Project{})

	// send email notif
	(s.Request{
		Uri:    cfg.Service.Notification + "/api/v1/email/send",
		Method: "POST",
		Body: m.BsonMap{
			"sender": "Ateon",
			"from":   "info@ateon.techh",
			"to":     email,
			"name":   name,
			"params": params,
		},
	}).Consume()
}

func SendEmailOrderReceipt(project prj.Project, om map[string]string, name, email string, attachments []string) {
	// set project params to get default settings
	params := hlp.GetParams(project)
	// merge maps parameters
	for k, v := range om {
		params[k] = v
	}
	// send email notif
	(s.Request{
		Uri:    cfg.Service.Notification + "/api/v1/email/send",
		Method: "POST",
		Body: m.BsonMap{
			"sender":      "Ateon",
			"from":        "info@ateon.tech",
			"to":          email,
			"name":        name,
			"params":      params,
			"attachments": strings.Join(attachments, "|"),
			"force":       true,
		},
	}).Consume()
}

func GenerateTrackingNumberV2(model, token string) (string, error) {
	modelToUse := model
	if model == dc.DraftOrder {
		// need to  use the order counter to not conflict with non-draft orders when resumed: DRF- to ORD-
		modelToUse = dc.Order
	}
	now := time.Now().Format(CardPaymentDateLayout)
	counter, err := dc.Get(token, modelToUse+Separator+now)
	if err != nil {
		return "", err
	}

	counterValue := counter.GetStringValue()
	if len(counterValue) < 4 {
		counterValue = h.AddLeftPadding(counterValue, 4)
	}

	prefix := "ORD"
	switch model {
	case dc.DraftOrder:
		prefix = "DRF"
	case dc.ReturnOrder:
		prefix = "RET"
	case dc.ReprocessOrder:
		prefix = "ADJ"
	}

	return strings.Join([]string{prefix, now, counterValue}, "-"), nil
}

func GenerateTrackingNumber(prefix string) string {
	letterRunes := []rune("ABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890")
	b := make([]rune, TrackingNumberLength)
	for i := range b {
		b[i] = letterRunes[rand.Intn(len(letterRunes))]
	}
	return prefix + string(b)
}

func (data Order) GetNewTrackingNumber(prefix string) string {
	tn := data.TrackingNumber
	idx := strings.Index(tn, "-")
	if idx > -1 {
		tn = prefix + tn[idx+1:]
	}

	return tn
}

func UpdateOrderStatus(ID string, data OrderStatusLog) {
	(s.Request{
		Uri:    cfg.Service.Order + "/api/v1/orders/" + ID + "/statuses",
		Method: "PUT",
		Body:   data,
	}).Consume()
}

func (data Order) Update() { // for updating metadata also
	(s.Request{
		Uri:    cfg.Service.Order + "/api/v1/orders/" + data.ID.(string),
		Method: "PUT",
		Body:   data,
	}).Consume()
}

func CheckIfAdminStatusTransitionValid(ctx iris.Context, old, new string) (*prj.Workflow, bool, string) {
	user := ctx.Values().Get("user").(u.Payload)
	token := ctx.GetHeader("Authorization")
	if user.ProjectId == "" {
		return nil, true, ""
	}
	wf := prj.GetProjectWorkflow(user.ProjectId, token)
	statuses, ok := wf.Transitions[old]
	if !ok {
		return nil, false, "status not found"
	}
	for _, status := range statuses {
		if new == status {
			return wf, true, ""
		}
	}
	return wf, false, "should be one of: " + strings.Join(statuses, ", ")
}

func ConvertToCartItem(product ProductDetail) ci.CartItem {
	// add to cart each
	return ci.CartItem{
		Quantity:         &product.Quantity,
		ProductId:        product.ProductId,
		VariantId:        product.VariantId,
		RelatedProductId: product.RelatedProductId,
	}
}

func ConvertToMenuCartItem(product ProductDetail) mci.MenuCartItem {
	customRecipes := []mn.Recipe{}
	for _, rcp := range product.CustomRecipes {
		customRecipes = append(customRecipes, mn.Recipe{
			ID:        rcp.RecipeId,
			VariantId: rcp.VariantId,
			Quantity:  &rcp.Quantity,
		})
	}
	relatedRecipes := []mn.Recipe{}
	for _, rcp := range product.RelatedRecipes {
		relatedRecipes = append(relatedRecipes, mn.Recipe{
			ID:        rcp.RecipeId,
			VariantId: rcp.VariantId,
			Quantity:  &rcp.Quantity,
		})
	}
	// add to cart each
	return mci.MenuCartItem{
		Quantity:       &product.Quantity,
		MenuId:         product.MenuId,
		CustomRecipes:  customRecipes,
		RelatedRecipes: relatedRecipes,
	}
}

func RecordDiscountUsage(data Order) error {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/discounts",
		Method: "POST",
		Body: LogOrderDiscount{
			OrderId:    data.ID.(string),
			UserId:     data.UserId,
			DiscountId: data.DiscountId,
		},
	}
	_, err := request.Consume()
	if err != nil {
		return err
	}
	return nil
}

func InitiateDailyOrderCounters(token string) {
	// initiate order data counters for 2 days
	// to make sure that if overnight shift,
	// there will already be counter for the next day
	now := time.Now()
	today := now.Format(CardPaymentDateLayout)
	tomorrow := now.AddDate(0, 0, 1).Format(CardPaymentDateLayout)
	for k := range dc.OrderModels {
		// for today
		(&dc.DataCounter{
			Model:     k + Separator + today, // need to append current date since series must be per day
			Value:     1,
			Increment: 1,
		}).Initiate(token)

		// for tomorrow
		(&dc.DataCounter{
			Model:     k + Separator + tomorrow, // then append for tomorrow
			Value:     1,
			Increment: 1,
		}).Initiate(token)
	}
}

func InitiateInvoiceCounters(deviceId, token string) {
	// initiate order invoice per device counter
	(&dc.DataCounter{
		Model:     dc.OrderInvoice + Separator + deviceId,
		Value:     1,
		Increment: 1,
	}).Initiate(token)

	// initiate debit notice per device counter
	(&dc.DataCounter{
		Model:     dc.DebitNotice + Separator + deviceId,
		Value:     1,
		Increment: 1,
	}).Initiate(token)

	// initiate credit notice per device counter
	(&dc.DataCounter{
		Model:     dc.CreditNotice + Separator + deviceId,
		Value:     1,
		Increment: 1,
	}).Initiate(token)
}

// need to put it here since it will be import loop in user service
func AddDeviceIdToToken(token, deviceId, assetTrackingNumber, serialNumber string) (user u.Payload, statusCode int, err error) {
	user = u.Payload{
		DeviceId: deviceId,
	}
	var response s.Response
	response, err = user.UpdateToken(token)
	statusCode = response.StatusCode
	if err != nil {
		return
	}

	if statusCode == iris.StatusOK {
		user.AssetTrackingNumber = assetTrackingNumber
		user.SerialNumber = serialNumber
		// initiate order invoice per device counter
		InitiateInvoiceCounters(deviceId, user.Token)
	}

	return
}
