package customer

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/kataras/iris/v12"
	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"
	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
	prj "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/project"
)

const (
	Module = "customers"
	Model  = "customer"
)

type Payload struct {
	// request
	AuthId          string      `json:"authId,omitempty" url:"authId"`
	RoleId          string      `json:"roleId,omitempty" url:"roleId" validate:"required"`
	MiddleName      string      `json:"middleName,omitempty" url:"middleName"`
	ModifiedByEmail string      `json:"modifiedByEmail,omitempty" url:"modifiedByEmail" validate:"required"`
	Warehouses      interface{} `json:"warehouses,omitempty" url:"warehouses"`
	IsRetail        bool        `json:"isRetail,omitempty" url:"isRetail"`
	StoreCode       string      `json:"storeCode,omitempty"`

	// profile info
	TelephoneNumber string `json:"telephoneNumber,omitempty" url:"telephoneNumber"`
	Salutation      string `json:"salutation,omitempty" url:"salutation"`
	Birthdate       string `json:"birthdate,omitempty" url:"birthdate"`
	Gender          string `json:"gender,omitempty" url:"gender"`
	NationalId      string `json:"nationalId,omitempty" url:"nationalId"`
	IBAN            string `json:"iban,omitempty" url:"iban"`
	BusinessName    string `json:"businessName,omitempty" url:"businessName"`
	BusinessStyle   string `json:"businessStyle,omitempty" url:"businessStyle"`
	FreelanceId     string `json:"freelanceId,omitempty" url:"freelanceId"`
	EmployeeNumber  string `json:"employeeNumber,omitempty" url:"employeeNumber"`
	CRNumber        string `json:"crNumber,omitempty" url:"crNumber"`
	Industry        string `json:"industry,omitempty" url:"industry"`
	ImageId         string `json:"imageId,omitempty" url:"imageId"`

	Translations map[string]map[string]string `json:"translations,omitempty" url:"translations"`

	// response
	ID                      string       `json:"_id,omitempty" url:"_id"`
	BranchUser              string       `json:"branchUser,omitempty" url:"branchUser"`
	Project                 *bool        `json:"project,omitempty" url:"project"`
	ProjectUrl              string       `json:"projectUrl,omitempty" url:"projectUrl"`
	HasActiveTempPassword   *bool        `json:"hasActiveTempPassword,omitempty" url:"hasActiveTempPassword"`
	TemporaryPassword       string       `json:"temporaryPassword,omitempty" url:"temporaryPassword"`
	CreatedAt               *time.Time   `json:"createdAt,omitempty"`
	UpdatedAt               *time.Time   `json:"updatedAt,omitempty"`
	ProjectDetails          *prj.Project `json:"projectDetails,omitempty" url:"projectDetails"`
	HasSupervisorValidation *bool        `json:"hasSupervisorValidation,omitempty" url:"hasSupervisorValidation"`
	SupervisorCode          string       `json:"supervisorCode,omitempty" url:"supervisorCode"`

	ModuleConfig interface{} `json:"moduleConfig,omitempty"`

	// login
	ChangePassword *bool  `json:"changePassword,omitempty"`
	Otp            string `json:"otp,omitempty"`
	// UseDefaultCategories *bool  `json:"useDefaultCategories,omitempty"`

	// for google login
	IdToken string `json:"idToken,omitempty"`

	// set password
	Token            string `json:"token,omitempty"`
	RefreshToken     string `json:"refreshToken,omitempty"`
	WithRefreshToken *bool  `json:"withRefreshToken,omitempty"`
	DeviceId         string `json:"deviceId,omitempty"`

	// search
	Search      string `json:"search,omitempty" url:"search"`
	NotBranches string `json:"notBranches,omitempty" url:"notBranches"`

	// flags: do not return
	GetInfoOnly    bool `json:"-"` // default is false
	WithoutModules bool `json:"-"` // default is false

	// for saving user tokens
	TokenId string `json:"-"`

	// translations
	BusinessNameTranslation map[string]string `json:"businessNameTranslation,omitempty" url:"-"`

	// merchant confirmation
	HasProject *bool `json:"hasProject,omitempty" url:"-"`
	HasBranch  *bool `json:"hasBranch,omitempty" url:"-"`

	// request
	Email               string      `json:"email,omitempty" url:"email"`
	ProjectId           string      `json:"projectId,omitempty" url:"projectId"`
	ForgotPasswordToken string      `json:"forgotPasswordToken,omitempty" url:"forgotPasswordToken"`
	IsPortal            bool        `json:"isPortal,omitempty" url:"isPortal"`
	Status              interface{} `json:"status,omitempty" url:"status" validate:"required"`
	Password            string      `json:"password,omitempty" url:"password"`
	GoogleEmail         *bool       `json:"googleEmail,omitempty" url:"googleEmail"`
	IsVerified          *bool       `json:"isVerified,omitempty"`
	VerificationStatus  string      `json:"verificationStatus,omitempty"`
	CreatedBy           string      `json:"createdBy,omitempty" url:"createdBy"`
	CountryCode         string      `json:"countryCode,omitempty"`

	// response
	FirstName              string `json:"firstName,omitempty" url:"firstName"`
	LastName               string `json:"lastName,omitempty" url:"lastName"`
	UserId                 string `json:"userId,omitempty" url:"userId"`
	ForgotPasswordLink     string `json:"forgotPasswordLink,omitempty" url:"forgotPasswordLink"`
	ProjectName            string `json:"projectName,omitempty" url:"projectName"`
	Name                   string `json:"name,omitempty" url:"name"`
	FullName               string `json:"fullName,omitempty" url:"fullName"`
	RoleCode               string `json:"roleCode,omitempty" url:"roleCode"`
	RoleName               string `json:"roleName,omitempty" url:"roleName"`
	PersonalId             string `json:"personalId,omitempty" url:"personalId"`
	MobileNumber           string `json:"mobileNumber,omitempty" url:"mobileNumber"`
	EmailVerificationLink  string `json:"emailVerificationLink,omitempty" url:"emailVerificationLink"`
	EmailVerificationToken string `json:"emailVerificationToken,omitempty" url:"emailVerificationToken"`
	VerificationCode       string `json:"verificationCode,omitempty"`
	Newsletter             *bool  `json:"newsletter,omitempty" url:"newsletter"`

	// for listing with order data
	TotalSales float64 `json:"totalSales,omitempty"`
	OrderCount *int    `json:"orderCount,omitempty"`
}

type SalesData struct {
	CustomerId string  `json:"customerId"`
	Amount     float64 `json:"amount"`
	Count      int     `json:"count"`
}

func UnmarshalResponse(response s.Response) (data Payload, err error) {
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

func UnmarshalMany(resp s.Response) (data []Payload, err error) {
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

func Filter(filter, projection m.BsonMap, pagination *h.SortPagination) (data Payload, statusCode int, err error) {
	proj := m.BsonMap{
		"_id": 1,
	}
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

	response, err := request.Consume()
	if err != nil {
		return data, statusCode, err
	}

	statusCode = response.StatusCode
	if statusCode == 200 {
		data, err = UnmarshalResponse(response)
	}

	return data, statusCode, err
}

func Raw(filter, projection m.BsonMap, pagination *h.SortPagination) (s.Response, error) {
	proj := m.BsonMap{
		"_id": 1,
	}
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

func FindOne(filter, projection m.BsonMap) (data Payload, statusCode int, err error) {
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

func FindMany(filter, projection m.BsonMap, pagination *h.SortPagination) (data []Payload, statusCode int, err error) {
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

func GetById(ID string) (data Payload, err error) {
	request := s.Request{
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/" + ID,
		Method: "GET",
	}
	res, err := request.Consume()
	if err != nil {
		return
	}
	if res.StatusCode != iris.StatusOK {
		err = errors.New(res.Message)
		return
	}
	data, _ = UnmarshalResponse(res)
	return
}

func (data *Payload) Insert() (s.Response, error) {
	b := h.StructToMap(data, "json", false)
	request := s.Request{
		Uri:    cfg.Services[Module] + "/api/v1/" + Module,
		Method: "POST",
		Body:   b,
	}

	response, err := request.Consume()
	if err != nil {
		return response, err
	}

	*data, err = UnmarshalResponse(response)

	return response, err
}

func (data SalesData) Update() (s.Response, error) {
	request := s.Request{
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/sales",
		Method: "POST",
		Body:   data,
	}

	return request.Consume()
}

func (data Payload) GetFullName() string {
	return data.FirstName + " " + data.LastName
}
