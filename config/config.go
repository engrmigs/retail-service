package config

import (
	"os"

	"github.com/go-rod/rod"

	gcc "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/config"
	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
)

var Services map[string]string
var Service service
var PemFileName string
var Env string
var Browser *rod.Browser
var TamaraApiToken string
var TamaraNotifToken string
var ZatcaDirectory string

type service struct {
	App            string
	Version        string
	Authentication string
	Log            string
	Media          string
	Notification   string
	Product        string
	Order          string
	Cms            string
	Tamara         string
}

func Init() {
	Service = service{
		App:            os.Getenv("APP_URL"),
		Authentication: os.Getenv("AUTH_URL"),
		Log:            os.Getenv("LOG_URL"),
		Media:          os.Getenv("MEDIA_URL"),
		Notification:   os.Getenv("NOTIFICATION_URL"),
		Product:        os.Getenv("PRODUCT_URL"),
		Order:          os.Getenv("ORDER_URL"),
		Cms:            os.Getenv("CMS_URL"),
		Tamara:         os.Getenv("TAMARA_URL"),
	}
	PemFileName = os.Getenv("PEM_FILENAME")
	Env = os.Getenv("ENV")
	TamaraApiToken = os.Getenv("TAMARA_API_TOKEN")
	TamaraNotifToken = os.Getenv("TAMARA_NOTIF_TOKEN")
	home, err := os.UserHomeDir()
	if err == nil {
		ZatcaDirectory = home + "/zatca/"
	}

	gcc.Conf = &gcc.Config{
		FileName:   os.Getenv("PEM_FILENAME"),
		IV:         os.Getenv("IV"),
		Key:        os.Getenv("KEY"),
		AppVersion: os.Getenv("APP_VERSION"),
		AppUrl:     os.Getenv("APP_URL"),
		DB: gcc.DbConfig{
			Database: "couchbase",
		},
	}

	Services = map[string]string{
		"auth":                         Service.Authentication,
		"users":                        Service.Authentication,
		"modules":                      Service.Authentication,
		"roles":                        Service.Authentication,
		"permission-groups":            Service.Authentication,
		"permissions":                  Service.Authentication,
		"personal-token":               Service.Authentication,
		"clients":                      Service.Authentication,
		"login":                        Service.Authentication,
		"signup":                       Service.Authentication,
		"token":                        Service.Authentication,
		"profile":                      Service.Authentication,
		"extended-profile":             Service.Authentication,
		"change-password":              Service.Authentication,
		"account":                      Service.Authentication,
		"authenticate":                 Service.Authentication,
		"projects":                     Service.Authentication,
		"integrations":                 Service.Authentication,
		"branches":                     Service.Authentication,
		"addresses":                    Service.Authentication,
		"contacts":                     Service.Authentication,
		"data-counters":                Service.Authentication,
		"customers":                    Service.Authentication,
		"banners":                      Service.Authentication,
		"media":                        Service.Media,
		"media-usages":                 Service.Media,
		"generate":                     Service.Media,
		"devices":                      Service.Media,
		"zatca":                        Service.Media,
		"logs":                         Service.Log,
		"data-logs":                    Service.Log,
		"form-logs":                    Service.Log,
		"analytics":                    Service.Log,
		"notification":                 Service.Notification,
		"email":                        Service.Notification,
		"types":                        Service.Product,
		"categories":                   Service.Product,
		"products":                     Service.Product,
		"product-variants":             Service.Product,
		"branch-stocks":                Service.Product,
		"product-attributes":           Service.Product,
		"master-stocks":                Service.Product,
		"warehouses":                   Service.Product,
		"warehouse-stocks":             Service.Product,
		"replenish-requests":           Service.Product,
		"replenish-items":              Service.Product,
		"replenish-histories":          Service.Product,
		"master-stocks-upload-history": Service.Product,
		"related-products":             Service.Product,
		"menus":                        Service.Product,
		"menu-categories":              Service.Product,
		"recipes":                      Service.Product,
		"shipping-locations":           Service.Order,
		"shipping-couriers":            Service.Order,
		"shipping-location-costs":      Service.Order,
		"shipping-prices":              Service.Order,
		"orders":                       Service.Order,
		"order-invoices":               Service.Order,
		"carts":                        Service.Order,
		"cart-items":                   Service.Order,
		"offline-payment-methods":      Service.Order,
		"card-transactions":            Service.Order,
		"discounts":                    Service.Order,
		"discounts/area-coverages":     Service.Order,
		"discounts/branches":           Service.Order,
		"discounts/categories":         Service.Order,
		"discounts/customers":          Service.Order,
		"discounts/customer-groups":    Service.Order,
		"discounts/free-items":         Service.Order,
		"discounts/products":           Service.Order,
		"refundables":                  Service.Order,
		"loyalty-memberships":          Service.Order,
		"loyalty-programs":             Service.Order,
		"reconciliations":              Service.Order,
		"menu-cart-items":              Service.Order,
		"tables":                       Service.Order,
		"kitchen-orders":               Service.Order,
		"order-types":                  Service.Order,
		"waiters":                      Service.Order,
	}

	// define error codes map
	dec := "ALH400"
	h.DefaultErrorCode = dec
	h.ErrorsMap = map[string]*h.ErrorData{
		dec: {
			Code:        dec,
			Title:       "Oops!",
			Description: "Something went wrong",
			Type:        1,
		},
		"PWD400": {
			Code:        "PWD400",
			Title:       "Oops!",
			Description: "Current password not allowed",
			Type:        1,
		},
		"PWD401": {
			Code:        "PWD401",
			Title:       "Oops!",
			Description: "Invalid password",
			Type:        2,
		},
		"PWD409": {
			Code:        "PWD409",
			Title:       "Oops!",
			Description: "New password same as old password",
			Type:        2,
		},
		"PWDCNF400": {
			Code:        "PWDCNF400",
			Title:       "Oops!",
			Description: "Confirm password does not match",
			Type:        2,
		},
		h.NoDocuments: {
			Code:        "RSC404",
			Title:       "Oops!",
			Description: "Failed to retrieve resource/s",
			Type:        1,
		},
		h.ExpiredToken: {
			Code:        "TKN401",
			Title:       "Oops!",
			Description: "Token is expired",
			Type:        1,
		},
		"TKN401": {
			Code:        "TKN401",
			Title:       "Oops!",
			Description: "Token is expired",
			Type:        1,
		},
		"TKN400": {
			Code:        "TKN400",
			Title:       "Oops!",
			Description: "Missing bearer token",
			Type:        1,
		},
		"TKN498": {
			Code:        "TKN498",
			Title:       "Oops!",
			Description: "Token is invalid",
			Type:        1,
		},
		"RSC400": {
			Code:        "RSC400",
			Title:       "Oops!",
			Description: "Resource already exists",
			Type:        1,
		},
		"RNM400": {
			Code:        "RNM400",
			Title:       "Oops!",
			Description: "Role name already exists",
			Type:        1,
		},
		"TKN409": {
			Code:        "TKN409",
			Title:       "Oops!",
			Description: "User data was updated",
			Type:        1,
		},
		"USR401": {
			Code:        "USR401",
			Title:       "Oops!",
			Description: "Unauthorized access",
			Type:        1,
		},
		"USRUPT409": {
			Code:        "USRUPT409",
			Title:       "Oops!",
			Description: "Modifying own data not allowed",
			Type:        1,
		},
		"USRDEL409": {
			Code:        "USRDEL409",
			Title:       "Oops!",
			Description: "Deleting own account not allowed",
			Type:        1,
		},
		"USRTKN409": {
			Code:        "USRTKN409",
			Title:       "Oops!",
			Description: "You have logged in from another device. Please login again.",
			Type:        1,
		},
		"EML400": {
			Code:        "EML400",
			Title:       "Oops!",
			Description: "Email is required",
			Type:        1,
		},
		"EML404": {
			Code:        "EML404",
			Title:       "Oops!",
			Description: "Invalid login. Account is not registered yet.",
			Type:        2,
		},
		"EML403": {
			Code:        "EML403",
			Title:       "Oops!",
			Description: "User role is not allowed",
			Type:        2,
		},
		"RLE401": {
			Code:        "RLE401",
			Title:       "Oops!",
			Description: "Unauthorized role",
			Type:        1,
		},
		"USR404": {
			Code:        "USR404",
			Title:       "Oops!",
			Description: "User does not exist",
			Type:        1,
		},
		"USR409": {
			Code:        "USR409",
			Title:       "Oops!",
			Description: "User already has password",
			Type:        1,
		},
		"USRSTS401": {
			Code:        "USRSTS401",
			Title:       "Oops!",
			Description: "Invalid account status",
			Type:        2,
		},
		// "USRSTS401": {
		// 	Code:        "USRSTS401",
		// 	Title:       "Oops!",
		// 	Description: "Deactivated account",
		// 	Type:        2,
		// },
		"USRSTS403": {
			Code:        "USRSTS403",
			Title:       "Oops!",
			Description: "Account already has password",
			Type:        2,
		},
		"USRSTS202": {
			Code:        "USRSTS202",
			Title:       "Oops!",
			Description: "Account still under approval",
			Type:        2,
		},
		"USRSTS405": {
			Code:        "USRSTS405",
			Title:       "Oops!",
			Description: "Invalid status update",
			Type:        2,
		},
		"USRSTS409": {
			Code:        "USRSTS409",
			Title:       "Oops!",
			Description: "Account is approved. Please set password first.",
			Type:        2,
		},
		"GGL400": {
			Code:        "GGL400",
			Title:       "Oops!",
			Description: "Invalid Google token",
			Type:        1,
		},
		"GGL401": {
			Code:        "GGL401",
			Title:       "Oops!",
			Description: "Account not allowed to log in via Google",
			Type:        2,
		},
		"RUS403": {
			Code:        "RUS403",
			Title:       "Oops!",
			Description: "User role is not allowed",
			Type:        2,
		},
		"RUSC403": {
			Code:        "RUSC403",
			Title:       "Oops!",
			Description: "Wrong Store Code entered. Please try again",
			Type:        2,
		},
		"RSG422": {
			Code:        "RSG422",
			Title:       "Oops!",
			Description: "Please input the required fields",
			Type:        1,
		},
		"CFP400": {
			Code:        "CFP400",
			Title:       "Oops!",
			Description: "Saving of forgot password request has failed",
			Type:        2,
		},
		"CFP409": {
			Code:        "CFP409",
			Title:       "Oops!",
			Description: "There is an existing forgot password request",
			Type:        2,
		},
		"CFP404": {
			Code:        "CFP404",
			Title:       "Oops!",
			Description: "Forgot password token does not exist",
			Type:        1,
		},
		"CRT404": {
			Code:        "CRT404",
			Title:       "Oops!",
			Description: "Cart does not exist",
			Type:        1,
		},
		"CRT400": {
			Code:        "CRT400",
			Title:       "Oops!",
			Description: "Cart computation error",
			Type:        1,
		},
		"CRT409": {
			Code:        "CRT409",
			Title:       "Oops!",
			Description: "Cart is empty",
			Type:        1,
		},
		"CRTITM400": {
			Code:        "CRTITM400",
			Title:       "Oops!",
			Description: "Quantity must be greater than or equal to 1",
			Type:        1,
		},
		"CEL422": {
			Code:        "CEL422",
			Title:       "Oops!",
			Description: "Email is required",
			Type:        1,
		},
		"CKO400": {
			Code:        "CKO400",
			Title:       "Oops!",
			Description: "Cart checkout has failed",
			Type:        1,
		},
		"IPA400": {
			Code:        "IPA400",
			Title:       "Oops!",
			Description: "Payment amount is less than total amount",
			Type:        1,
		},
		"SPPTTL400": {
			Code:        "SPPTTL400",
			Title:       "Oops!",
			Description: "Total split payment amount is less than total amount",
			Type:        1,
		},
		"SPRTTL400": {
			Code:        "SPRTTL400",
			Title:       "Oops!",
			Description: "Total split refund amount is less than total amount",
			Type:        1,
		},
		"SPVPWD401": {
			Code:        "SPVPWD401",
			Title:       "Oops!",
			Description: "Invalid administrator password",
			Type:        2,
		},
		"SPVCDE404": {
			Code:        "SPVCDE404",
			Title:       "Oops!",
			Description: "Administrator code not set",
			Type:        2,
		},
		"SPVCDE401": {
			Code:        "SPVCDE401",
			Title:       "Oops!",
			Description: "Invalid administrator code",
			Type:        2,
		},
		"SPV400": {
			Code:        "SPV400",
			Title:       "Oops!",
			Description: "Please select a supervisor",
			Type:        2,
		},
		"UORD400": {
			Code:        "UORD400",
			Title:       "Oops!",
			Description: "Update order has failed",
			Type:        2,
		},
		"ORD409": {
			Code:        "ORD409",
			Title:       "Oops!",
			Description: "Order does not exists",
			Type:        2,
		},
		"ORDINV409": {
			Code:        "ORDINV409",
			Title:       "Oops!",
			Description: "Order invoice does not exists",
			Type:        2,
		},
		"WRKFLW404": {
			Code:        "WRKFLW404",
			Title:       "Oops!",
			Description: "Project workflow not found",
			Type:        2,
		},
		"RETORD409": {
			Code:        "RETORD409",
			Title:       "Oops!",
			Description: "Order was already returned",
			Type:        2,
		},
		"RETPRD401": {
			Code:        "RETPRD401",
			Title:       "Oops!",
			Description: "Order was already 3 days due",
			Type:        2,
		},
		"RETPRD400": {
			Code:        "RETPRD400",
			Title:       "Oops!",
			Description: "Please select a product",
			Type:        2,
		},
		"CALORD409": {
			Code:        "CALORD409",
			Title:       "Oops!",
			Description: "Order was already cancelled",
			Type:        2,
		},
		"REFORD409": {
			Code:        "REFORD409",
			Title:       "Oops!",
			Description: "Order was already refunded",
			Type:        2,
		},
		"RESORD409": {
			Code:        "RESORD409",
			Title:       "Oops!",
			Description: "Order was already processed",
			Type:        2,
		},
		"SPP400": {
			Code:        "SPP400",
			Title:       "Oops!",
			Description: "At least one split payment is required",
			Type:        2,
		},
		"CRDPAY400": {
			Code:        "CRDPAY400",
			Title:       "Oops!",
			Description: "Invalid card payment data",
			Type:        2,
		},
		"CPYTXN400": {
			Code:        "CPYTXN400",
			Title:       "Oops!",
			Description: "Invalid card payment",
			Type:        2,
		},
		"CPYTXN409": {
			Code:        "CPYTXN409",
			Title:       "Oops!",
			Description: "Card payment already processed",
			Type:        2,
		},
		"CPYREF409": {
			Code:        "CPYREF409",
			Title:       "Oops!",
			Description: "Card payment already refunded",
			Type:        2,
		},
		"SPPCSH400": {
			Code:        "SPPCSH400",
			Title:       "Oops!",
			Description: "Only one cash payment is allowed",
			Type:        2,
		},
		"TRMDTA404": {
			Code:        "TRMDTA404",
			Title:       "Oops!",
			Description: "Terminal response is required",
			Type:        2,
		},
		"TRMDTA400": {
			Code:        "TRMDTA400",
			Title:       "Oops!",
			Description: "Invalid terminal response",
			Type:        2,
		},
		"CRFTXN400": {
			Code:        "CRFTXN400",
			Title:       "Oops!",
			Description: "Invalid card refund",
			Type:        2,
		},
		"DTACNT404": {
			Code:        "DTACNT404",
			Title:       "Oops!",
			Description: "Data counter not found",
			Type:        2,
		},
		"PRM401": {
			Code:        "PRM401",
			Title:       "Oops!",
			Description: "Role does not have set permissions",
			Type:        2,
		},
		"PRM409": {
			Code:        "PRM409",
			Title:       "Oops!",
			Description: "Unauthorized action",
			Type:        2,
		},
		"SKU404": {
			Code:        "SKU404",
			Title:       "Oops!",
			Description: "SKU not found",
			Type:        2,
		},
		"SKU409": {
			Code:        "SKU409",
			Title:       "Oops!",
			Description: "SKU is linked to 2 or more products",
			Type:        2,
		},
		"SKUVAR409": {
			Code:        "SKUVAR409",
			Title:       "Oops!",
			Description: "SKU is linked to 2 or more product variants",
			Type:        2,
		},
		"PRD404": {
			Code:        "PRD404",
			Title:       "Oops!",
			Description: "Product is not available",
			Type:        2,
		},
		"PRDVAR404": {
			Code:        "PRDVAR404",
			Title:       "Oops!",
			Description: "Product variant is not available",
			Type:        2,
		},
		"USRMBL404": {
			Code:        "USRMBL404",
			Title:       "Oops!",
			Description: "Mobile number not found",
			Type:        2,
		},
		"USRMBL409": {
			Code:        "USRMBL409",
			Title:       "Oops!",
			Description: "Mobile number already used",
			Type:        2,
		},
		"USRMBL400": {
			Code:        "USRMBL400",
			Title:       "Oops!",
			Description: "Mobile number is required",
			Type:        2,
		},
		"OTP400": {
			Code:        "OTP400",
			Title:       "Oops!",
			Description: "Wrong OTP entered. Please try again",
			Type:        2,
		},
		"USRLNK404": {
			Code:        "USRLNK404",
			Title:       "Oops!",
			Description: "User linked to the mobile number not found",
			Type:        2,
		},
		"PRJ403": {
			Code:        "PRJ403",
			Title:       "Oops!",
			Description: "Project is disabled",
			Type:        1,
		},
		"PRJ481": {
			Code:        "PRJ481",
			Title:       "Oops!",
			Description: "Licenses have expired. Please contact Ateon sales representative to proceed.",
			Type:        1,
		},
		"INSAPP400": {
			Code:        "INSAPP400",
			Title:       "Oops!",
			Description: "Invalid installment app",
			Type:        1,
		},
		"INSAPP422": {
			Code:        "INSAPP422",
			Title:       "Oops!",
			Description: "Installment payment cannot be processed",
			Type:        1,
		},
		"INSAPP409": {
			Code:        "INSAPP409",
			Title:       "Oops!",
			Description: "Installment payment already processed",
			Type:        1,
		},
		"INSREF422": {
			Code:        "INSREF422",
			Title:       "Oops!",
			Description: "Installment refund cannot be processed",
			Type:        1,
		},
		"INSREF400": {
			Code:        "INSREF400",
			Title:       "Oops!",
			Description: "Installment refund failed",
			Type:        1,
		},
		"WRKFLW500": {
			Code:        "WRKFLW500",
			Title:       "Oops!",
			Description: "Failed to retrieve project workflow",
			Type:        1,
		},
		"ORDPAY409": {
			Code:        "ORDPAY409",
			Title:       "Oops!",
			Description: "Order is already paid",
			Type:        1,
		},
		"TMRORD400": {
			Code:        "TMRORD400",
			Title:       "Oops!",
			Description: "Tamara order creation failed",
			Type:        1,
		},
		"TRKNUM500": {
			Code:        "TRKNUM500",
			Title:       "Oops!",
			Description: "Tracking number generation failed",
			Type:        1,
		},
		"DVC400": {
			Code:        "DVC400",
			Title:       "Oops!",
			Description: "Device does not belong to the branch",
			Type:        1,
		},
		"DVC401": {
			Code:        "DVC401",
			Title:       "Oops!",
			Description: "Unauthorized device configuration",
			Type:        1,
		},
		"DVC409": {
			Code:        "DVC409",
			Title:       "Oops!",
			Description: "Device is already paired",
			Type:        1,
		},
		"DVCOTP400": {
			Code:        "DVCOTP400",
			Title:       "Oops!",
			Description: "Device OTP not set in CMS. Please contact administrator",
			Type:        1,
		},
		"KSKQRC401": {
			Code:        "KSKQRC401",
			Title:       "Oops!",
			Description: "Invalid QR Code. The QR code you scanned is not linked to any table in our system. Please try again or ask our staff for assistance.",
			Type:        1,
		},
		"KSKQRC404": {
			Code:        "KSKQRC404",
			Title:       "Oops!",
			Description: "The QR code you scanned is not linked to any table in our system. Please try again or ask our staff for assistance.",
			Type:        1,
		},
		"KSKQRC409": {
			Code:        "KSKQRC409",
			Title:       "Oops!",
			Description: "The QR code you scanned is already linked to an order. Please ask our staff for assistance.",
			Type:        1,
		},
		"KSKTKN422": {
			Code:        "KSKTKN422",
			Title:       "Oops!",
			Description: "Failed to create session. Please try again.",
			Type:        1,
		},
		"KSKTKN401": {
			Code:        "KSKTKN401",
			Title:       "Oops!",
			Description: "Session invalid.",
			Type:        1,
		},
		"KSKTKN400": {
			Code:        "KSKTKN400",
			Title:       "Oops!",
			Description: "Session expired.",
			Type:        1,
		},
		"TKNDVC409": {
			Code:        "TKNDVC409",
			Title:       "Oops!",
			Description: "Device already set",
			Type:        1,
		},
	}

	// Browser = rod.New().MustConnect() // transferred generation of receipt in media service
}
