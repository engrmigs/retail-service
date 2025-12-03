package tamara

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/kataras/iris/v12"

	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
)

const (
	Name            = "Tamara"
	SmallCaseName   = "tamara"
	Pending         = "new"
	Declined        = "declined"
	Expired         = "expired"
	Approved        = "approved"
	Authorised      = "authorised"
	Captured        = "fully_captured"
	PartialSuccess  = "partially_captured"
	Refunded        = "fully_refunded"
	PartialRefunded = "partially_refunded"
	Canceled        = "canceled"
	Updated         = "updated"
)

var StatusCodeMap = map[string]int{
	"":                   400,
	"new":                400,
	"approved":           400,
	"authorised":         400,
	"updated":            400,
	"declined":           401,
	"expired":            401,
	"fully_refunded":     401,
	"partially_refunded": 401,
	"canceled":           401,
}

var ErrorMessageMap = map[string]string{
	"":                   "Failed to retrieve tamara payment status",
	"new":                "Tamara payment not yet completed",
	"approved":           "Tamara payment not yet completed",
	"authorised":         "Tamara payment not yet completed",
	"updated":            "Tamara payment not yet completed",
	"declined":           "Tamara payment was declined. Please try other payment option.",
	"expired":            "Tamara payment already expired. Please try other payment option.",
	"fully_refunded":     "Tamara payment already refunded.",
	"partially_refunded": "Tamara payment already refunded.",
	"canceled":           "Tamara payment was cancelled.",
}

type Request struct {
	Url    string `json:"url,omitempty"`
	Method string `json:"method,omitempty"`
	Body   *Data  `json:"body,omitempty"`
}

type AdditionalData struct {
	StoreCode string `json:"store_code,omitempty"`
}

type Amount struct {
	Amount   float64 `json:"amount,omitempty"`
	Currency string  `json:"currency,omitempty"`
}

type Consumer struct {
	PhoneNumber string `json:"phone_number,omitempty"`
}

type Data struct {
	// request
	// createoOrder
	DeviceId       string          `json:"deviceId,omitempty"`
	Amount         *Amount         `json:"amount,omitempty"`
	OrderNumber    string          `json:"order_number,omitempty"`
	Locale         string          `json:"locale,omitempty"`
	AdditionalData *AdditionalData `json:"additional_data,omitempty"`
	StoreCode      string          `json:"storeCode,omitempty"`

	// update order
	OrderReferenceId string `json:"order_reference_id,omitempty"`

	// refund
	TotalAmount      *Amount `json:"total_amount,omitempty"`
	Comment          string  `json:"comment,omitempty"`
	MerchantRefundId string  `json:"merchant_refund_id,omitempty"`

	// response
	// createOrder
	CheckoutId       string `json:"checkout_id,omitempty"`
	OrderId          string `json:"order_id,omitempty"`
	CheckoutDeeplink string `json:"checkout_deeplink,omitempty"`

	// get order
	Consumer    *Consumer `json:"consumer,omitempty"`
	PaymentType string    `json:"payment_type,omitempty"`
	Instalments *int      `json:"instalments,omitempty"`

	// update order
	Message string `json:"message,omitempty"`

	// refund
	RefundId       string  `json:"refund_id,omitempty"`
	CaptureId      string  `json:"capture_id,omitempty"`
	Status         string  `json:"status,omitempty"`
	RefundedAmount *Amount `json:"refunded_amount,omitempty"`
}

func (data Request) consume() (b []byte, statusCode int, err error) {
	host, apiToken := cfg.Service.Tamara, cfg.TamaraApiToken
	method := data.Method
	url := host + data.Url

	body := data.Body
	var reader *bytes.Reader
	var deviceId string
	if body != nil {
		deviceId = body.DeviceId
	}
	b, err = json.Marshal(body)
	if err != nil {
		return
	}
	reader = bytes.NewReader(b)

	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Timeout: time.Second * 40,
	}
	req, err := http.NewRequest(method, url, reader)

	if err != nil {
		return
	}

	req.Header.Add("X-Device-Id", deviceId)
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("Authorization", "Bearer "+apiToken)

	res, err := client.Do(req)
	if err != nil {
		return
	}
	defer res.Body.Close()

	statusCode = res.StatusCode

	b, err = io.ReadAll(res.Body)
	if err != nil {
		return
	}

	return
}

func (request Request) Consume() (data Data, statusCode int, err error) {
	bytes, statusCode, err := request.consume()
	if err != nil {
		return data, statusCode, err
	}

	err = json.Unmarshal(bytes, &data)

	return
}

func (data *Data) CreateOrder() (int, error) {
	req := Request{
		Url:    "/checkout/in-store",
		Method: iris.MethodPost,
		Body:   data,
	}
	bytes, sc, err := req.consume()
	if err != nil {
		return sc, err
	}

	return sc, json.Unmarshal(bytes, data)
}

func Cancel(checkoutId, orderId string) (Data, int, error) {
	req := Request{
		Url:    "/checkout/" + checkoutId + "/void?order_id=" + orderId,
		Method: iris.MethodPost,
	}

	return req.Consume()
}

func Get(orderId string) (Data, int, error) {
	req := Request{
		Url:    "/orders/" + orderId,
		Method: iris.MethodGet,
	}

	return req.Consume()
}

// poll for 15s to get order data to check if successful
func Poll(orderId string) (Data, int, error) {
	tamaraData, sc, err := Get(orderId)
	for i := 0; i < 5; i++ {
		retry := false
		if sc != iris.StatusOK || err != nil || tamaraData.Status != Captured {
			retry = true
		}
		if tamaraData.Status == Captured {
			break
		}
		if retry {
			time.Sleep(3000 * time.Millisecond) // sleep for 3s before consuming again
			tamaraData, sc, err = Get(orderId)
		}
	}

	return tamaraData, sc, err
}

func UpdateReferenceId(orderId, trackingNumber string) (Data, int, error) {
	req := Request{
		Url:    "/orders/" + orderId + "/reference-id",
		Method: iris.MethodPut,
		Body: &Data{
			OrderReferenceId: trackingNumber,
		},
	}

	return req.Consume()
}

func (data *Data) Refund(orderId string) (Data, int, error) {
	req := Request{
		Url:    "/payments/simplified-refund/" + orderId,
		Method: iris.MethodPost,
		Body:   data,
	}

	return req.Consume()
}
