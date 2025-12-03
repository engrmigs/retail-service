package zatca

import (
	"strconv"

	"github.com/google/uuid"
	"github.com/kataras/iris/v12"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"

	b "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/branch"
	dc "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/data_counter"
	d "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/device"
	p "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/project"
	u "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/user"
)

type CsrData struct {
	AssetTrackingNumber    string `json:"assetTrackingNumber"`
	SerialNumber           string `json:"serialNumber"`
	OrganizationIdentifier string `json:"organizationIdentifier"`
	OrganizationUnitName   string `json:"organizationUnitName"`
	OrganizationName       string `json:"organizationName"`
	CountryName            string `json:"countryName"`
	InvoiceType            string `json:"invoiceType"` // default: 0100
	Location               string `json:"location"`
	Industry               string `json:"industry"`
	EmailAddress           string `json:"emailAddress"`
	Otp                    string `json:"otp"`
}

type Country struct {
	Code string `xml:"cbc:IdentificationCode"`
}

type Address struct {
	StreetName          string  `xml:"cbc:StreetName"`
	BuildingNumber      string  `xml:"cbc:BuildingNumber"`
	CitySubdivisionName string  `xml:"cbc:CitySubdivisionName"`
	City                string  `xml:"cbc:CityName"`
	PostalZone          string  `xml:"cbc:PostalZone"`
	Country             Country `xml:"cac:Country"`
}

type InvoiceItem struct {
	Name      string
	Quantity  float64
	Price     float64
	TaxAmount float64
}

type SimplifiedInvoice struct {
	InvoiceId          string
	InvoiceTypeCode    string
	BillingReferenceId string
	PaymentMeansCode   string
	SupplierName       string
	TIN                string
	VATNumber          string
	CustomerName       string
	Items              []InvoiceItem
	PreviousHash       string
	Address            Address
}

func Onboard(user u.Payload, token string, csrData CsrData) (data d.Device, response s.Response, err error) {
	projectId := user.ProjectId
	project, err := p.FindByIdAndToken(token, projectId)
	if err != nil {
		return data, response, err
	}
	vatNumber := strconv.FormatFloat(project.VatNumber, 'f', -1, 64)

	// get branch data
	branchId, branchName, location := "", "", ""
	arr := []b.Branch{}
	h.Copy(user.Branches, &arr)
	if len(arr) > 0 && arr[0].ID != nil { // check if branches array
		branchId = arr[0].ID.(string)
	} else { // check if string array
		bIds := user.GetBranchesStringArray()
		if len(bIds) > 0 { // if not string array
			branchId = bIds[0]
		}
	}

	branch, sc, err := b.FindById(branchId, token)
	if sc != iris.StatusOK {
		return data, response, err
	}
	branchName = branch.Name
	branch.AttachBranchLinkedData(token)
	address := branch.Address
	if address != nil {
		// location = address.GetLocationString()
		// national address is mapped on address line2
		location = address.AddressLine2
	}
	if location == "" {
		location = "RRRD2929" // set value
	}

	// get email
	// contact, _, _ := con.FindOne(m.BsonMap{
	// 	"model":       "branch",
	// 	"contactType": "email",
	// 	"referenceId": branchId,
	// }, m.BsonMap{
	// 	"contactValue": 1,
	// }, token)
	// email := contact.ContactValue

	atn := csrData.AssetTrackingNumber
	sn := csrData.SerialNumber
	temp := d.Device{
		ProjectId: projectId,
		BranchId:  branchId,
	}
	if atn == "" || sn == "" {
		counter, err := dc.Get(token, dc.Device)
		if err != nil {
			return data, response, err
		}
		val := counter.GetStringValue()
		if atn == "" {
			csrData.AssetTrackingNumber = vatNumber + "-" + val
		}
		if sn == "" {
			csrData.SerialNumber = "1-Ateon|2-" + val + "|3-" + uuid.NewString()
		}
	} else {
		temp.AssetTrackingNumber = atn
		temp.SerialNumber = sn
	}

	// set data
	csrData.OrganizationIdentifier = vatNumber
	tin := branch.TIN
	if tin != "" && len(vatNumber) >= 11 && vatNumber[10] == '1' {
		branchName = tin
	}
	csrData.OrganizationUnitName = branchName
	csrData.OrganizationName = project.Name
	csrData.CountryName = "SA"   // default
	csrData.InvoiceType = "0100" // default
	csrData.Location = location
	csrData.Industry = project.IndustryType

	zatcaData := Data{
		Device:  temp,
		CsrData: csrData,
		SimplifiedInvoice: SimplifiedInvoice{
			InvoiceId:    "INV-00001",
			SupplierName: project.Name,
			VATNumber:    vatNumber,
			TIN:          tin,
			CustomerName: "Walk-in Customer",
			Items: []InvoiceItem{
				{Name: "Coffee Beans", Quantity: 2, Price: 100, TaxAmount: 15},
				{Name: "Milk", Quantity: 1, Price: 50, TaxAmount: 7.5},
			},
			Address: Address{
				City:                address.City.CityMunicipalityDescription,
				Country:             Country{Code: "SA"},
				StreetName:          address.StreetName,
				BuildingNumber:      address.BuildingNumber,
				CitySubdivisionName: address.CitySubdivisionName,
				PostalZone:          address.ZipCode,
			},
		},
	}

	return zatcaData.Onboard()
}
