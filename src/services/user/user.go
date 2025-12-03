package user

import (
	"encoding/json"
	"net/url"
	"strings"
	"time"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"
	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
	hlp "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/helpers"
	b "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/branch"
	d "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/device"
	p "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/permission"
	prj "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/project"
)

const (
	module               = "users"
	Success              = 200
	DefaultCustomerEmail = "walkin_customer@yopmail.com"
)

type User struct {
	ID     interface{} `json:"_id,omitempty" url:"_id"`
	RoleId string      `json:"roleId,omitempty" url:"roleId"`
	// ProfileId string      `json:"profileId,omitempty" url:"referenceId"`
	Type        string      `json:"type,omitempty" url:"type"`
	Provider    string      `json:"provider,omitempty" url:"provider"`
	AuthId      string      `json:"authId,omitempty" url:"authId"`
	Password    string      `json:"password,omitempty" url:"password"`
	Pin         string      `json:"pin,omitempty" url:"pin"`
	ExternalId  string      `json:"externalId,omitempty" url:"externalId"`
	Status      interface{} `json:"status,omitempty" url:"status"`
	ProjectId   string      `json:"projectId,omitempty" url:"projectId"`
	Newsletter  *bool       `json:"newsletter,omitempty" url:"newsletter"`
	GoogleEmail *bool       `json:"googleEmail,omitempty" url:"googleEmail"`
	Branches    []string    `json:"branches,omitempty" url:"branches"`
	// ExpiredAt           *time.Time  `json:"expiredAt,omitempty" url:"expiredAt"`
	// LastChangedAt       *time.Time  `json:"lastChangedAt,omitempty" url:"lastChangedAt"`
	Otp                 string     `json:"otp,omitempty" url:"otp"`
	CreatedBy           string     `json:"createdBy,omitempty" url:"createdBy"`
	UpdatedBy           string     `json:"updatedBy,omitempty" url:"updatedBy"`
	VerifyLink          string     `json:"verifyLink,omitempty" url:"verifyLink"`
	VerifyLinkCreatedAt *time.Time `json:"verifyLinkCreatedAt,omitempty" url:"verifyLinkCreatedAt"`
	// Code                *int    `json:"code,omitempty" url:"code"`

	// profile data
	AlternateEmail string `json:"alternateEmail,omitempty" url:"alternateEmail"`
	Salutation     string `json:"salutation,omitempty" url:"salutation"`
	FirstName      string `json:"firstName,omitempty" url:"firstName"`
	MiddleName     string `json:"middleName,omitempty" url:"middleName"`
	LastName       string `json:"lastName,omitempty" url:"lastName"`
	FullName       string `json:"fullName,omitempty" url:"fullName"`
	Birthdate      string `json:"birthdate,omitempty" url:"birthdate"`
	Gender         string `json:"gender,omitempty" url:"gender"`
	LoyaltyNumber  string `json:"loyaltyNumber,omitempty" url:"loyaltyNumber"`
	CardType       string `json:"cardType,omitempty" url:"cardType"`
	CardNumber     string `json:"cardNumber,omitempty" url:"cardNumber"`
	ImageId        string `json:"imageId,omitempty" url:"imageId"`
	FrontImageId   string `json:"frontImageId,omitempty" url:"frontImageId"`
	BackImageId    string `json:"backImageId,omitempty" url:"backImageId"`
	IsCardVerified *bool  `json:"isCardVerified,omitempty" url:"isCardVerified"`

	HasSupervisorValidation *bool  `json:"hasSupervisorValidation,omitempty" url:"hasSupervisorValidation"`
	SupervisorCode          string `json:"supervisorCode,omitempty" url:"supervisorCode"`

	CreatedAt *time.Time `json:"createdAt,omitempty" url:"-"`
	UpdatedAt *time.Time `json:"updatedAt,omitempty" url:"-"`
}

type Payload struct {
	// request
	Status          interface{} `json:"status,omitempty" url:"status" validate:"required"`
	RoleId          string      `json:"roleId,omitempty" url:"roleId" validate:"required"`
	FirstName       string      `json:"firstName,omitempty" url:"firstName" validate:"required"`
	MiddleName      string      `json:"middleName,omitempty" url:"middleName"`
	LastName        string      `json:"lastName,omitempty" url:"lastName" validate:"required"`
	Email           string      `json:"email,omitempty" url:"email" validate:"required"`
	MobileNumber    string      `json:"mobileNumber,omitempty" url:"mobileNumber" validate:"required"`
	ProjectId       string      `json:"projectId,omitempty" url:"projectId"`
	GoogleEmail     *bool       `json:"googleEmail,omitempty" url:"googleEmail" validate:"required"`
	ModifiedByEmail string      `json:"modifiedByEmail,omitempty" url:"modifiedByEmail" validate:"required"`
	Branches        interface{} `json:"branches,omitempty" url:"branches"`
	IsRetail        bool        `json:"isRetail,omitempty" url:"isRetail"`

	// response
	ID                      string       `json:"_id,omitempty" url:"_id"`
	RoleName                string       `json:"roleName,omitempty" url:"roleName"`
	RoleCode                string       `json:"roleCode,omitempty" url:"roleCode"`
	BranchUser              string       `json:"branchUser,omitempty" url:"branchUser"`
	Project                 *bool        `json:"project,omitempty" url:"project"`
	Name                    string       `json:"name,omitempty" url:"name"`
	ProjectName             string       `json:"projectName,omitempty" url:"projectName"`
	ProjectUrl              string       `json:"projectUrl,omitempty" url:"projectUrl"`
	HasActiveTempPassword   *bool        `json:"hasActiveTempPassword,omitempty" url:"hasActiveTempPassword"`
	TemporaryPassword       string       `json:"temporaryPassword,omitempty" url:"temporaryPassword"`
	CreatedAt               *time.Time   `json:"createdAt,omitempty"`
	UpdatedAt               *time.Time   `json:"updatedAt,omitempty"`
	ProjectDetails          *prj.Project `json:"projectDetails,omitempty" url:"projectDetails"`
	AuthId                  string       `json:"authId,omitempty" url:"authId"`
	HasSupervisorValidation *bool        `json:"hasSupervisorValidation,omitempty" url:"hasSupervisorValidation"`
	SupervisorCode          string       `json:"supervisorCode,omitempty" url:"supervisorCode"`
	FullName                string       `json:"fullName,omitempty" url:"fullName"`

	ModuleConfig interface{} `json:"moduleConfig,omitempty"`

	// login
	Password             string `json:"password,omitempty"`
	ChangePassword       *bool  `json:"changePassword,omitempty"`
	UseDefaultCategories *bool  `json:"useDefaultCategories,omitempty"`

	// for google login
	IdToken string `json:"idToken,omitempty"`

	// set password
	Token   string               `json:"token,omitempty"`
	Modules []p.PermissionModule `json:"modules,omitempty"`

	// search
	Search string `json:"search,omitempty" url:"search"`

	// flags: do not return
	GetInfoOnly    bool `json:"-"` // default is false
	WithoutModules bool `json:"-"` // default is false

	// for zatca
	DeviceId            string     `json:"deviceId,omitempty"`
	AssetTrackingNumber string     `json:"assetTrackingNumber,omitempty"`
	SerialNumber        string     `json:"serialNumber,omitempty"`
	Devices             []d.Device `json:"devices,omitempty"`

	// for kiosk
	TableId string `json:"tableId,omitempty"`
	IsKiosk bool   `json:"isKiosk,omitempty" url:"isKiosk"`
}

type ForgotPasswordPayload struct {
	Email     string `json:"email" url:"email" validate:"required"`
	IsRetail  bool   `json:"isRetail,omitempty" url:"isRetail"`
	ProjectId string `json:"projectId,omitempty" url:"projectId"`
}

type LoginPayload struct {
	Email          string `json:"email" url:"email" validate:"required"`
	Password       string `json:"password" url:"password" validate:"required"`
	MobileNumber   string `json:"mobileNumber" url:"mobileNumber"`
	Otp            string `json:"otp" url:"otp"`
	StoreCode      string `json:"storeCode" url:"storeCode"`
	IsRetail       bool   `json:"isRetail,omitempty" url:"isRetail"`
	ProjectId      string `json:"projectId,omitempty" url:"projectId"`
	UserId         string `json:"userId" url:"userId"`
	SupervisorCode string `json:"supervisorCode" url:"supervisorCode"`
	GetInfoOnly    bool   `json:"-"`
	WithoutModules bool   `json:"-"`

	// for zatca
	AssetTrackingNumber string `json:"assetTrackingNumber,omitempty"`
	SerialNumber        string `json:"serialNumber,omitempty"`
	DeviceOtp           string `json:"deviceOtp,omitempty"`
}

type SetPasswordData struct {
	Email             string `json:"email,omitempty" url:"email" validate:"required"`
	TemporaryPassword string `json:"temporaryPassword" validate:"required,min=8"`
	Password          string `json:"password" validate:"required,min=8"`
	ConfirmPassword   string `json:"confirmPassword" validate:"required,min=8"`
	ProjectId         string `json:"projectId,omitempty"`
	IsRetail          bool   `json:"isRetail,omitempty" url:"isRetail"`
}

func (p *User) Unmarshal(response s.Response) error {
	bytes, err := json.Marshal(response.Data)
	if err != nil {
		return err
	}
	err = json.Unmarshal(bytes, p)
	if err != nil {
		return err
	}
	return nil
}

func (lr *Payload) Unmarshal(response s.Response) error {
	bytes, err := json.Marshal(response.Data)
	if err != nil {
		return err
	}

	err = json.Unmarshal(bytes, &lr)
	if err != nil {
		return err
	}
	return nil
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

func (data Payload) GetBranchesStringArray() (arr []string) {
	h.Copy(data.Branches, &arr)
	return arr
}

func (data Payload) GetBranches() (arr []b.Branch) {
	h.Copy(data.Branches, &arr)
	return arr
}

func SendTemporaryPassword(response s.Response, name ...string) {
	if response.StatusCode == Success {
		usr := Payload{}
		usr.Unmarshal(response)

		pName := usr.ProjectName
		if pName != "" {
			pName += " "
		}
		tName := "NEW_CMS_USER"
		if len(name) > 0 { // if there is a template name passed
			tName = name[0]
		} else if h.IsTrue(usr.GoogleEmail) {
			tName = "NEW_CMS_USER_GOOGLE"
		}

		// TODO: get project settings first to change default values
		params := hlp.GetParams(prj.Project{})

		// set main template parameters
		params["roleName"] = usr.RoleName
		params["projectName"] = pName
		params["cms"] = cfg.Service.Cms
		params["firstName"] = usr.FirstName
		params["username"] = usr.Email
		params["password"] = usr.TemporaryPassword

		// send email notif
		(s.Request{
			Uri:    cfg.Service.Notification + "/api/v1/email/send",
			Method: "POST",
			Body: m.BsonMap{
				"sender": "Ateon",
				"from":   "info@ateon.tech",
				"to":     usr.Email,
				"name":   tName,
				"params": params,
			},
		}).Consume()
	}
}

func (data *Payload) Filter() {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/filter?authId=" + data.Email,
		Method: "GET",
	}

	response, err := request.Consume()
	if err == nil {
		*data, _ = UnmarshalResponse(response)
	}
}

func SendSuccessfulPasswordSetting(response s.Response, name string) {
	if response.StatusCode == Success {
		usr := Payload{}
		usr.Unmarshal(response)

		pName := usr.ProjectName

		// TODO: get project settings first to change default values
		params := hlp.GetParams(prj.Project{})

		// set main template parameters
		params["roleName"] = usr.RoleName
		params["projectName"] = pName
		params["retailLink"] = cfg.Service.Cms
		params["firstName"] = usr.FirstName
		params["username"] = usr.Email

		// send email notif
		(s.Request{
			Uri:    cfg.Service.Notification + "/api/v1/email/send",
			Method: "POST",
			Body: m.BsonMap{
				"sender": "Ateon",
				"from":   "info@ateon.tech",
				"to":     usr.Email,
				"name":   name,
				"params": params,
			},
		}).Consume()
	}
}

func GetByRoleCode(filter, projection m.BsonMap, pagination *h.SortPagination, token string) (data Payload, statusCode int, err error) {
	proj := m.BsonMap{
		"_id": 1,
	}
	if len(projection) > 0 {
		proj = projection
	}
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/get-by-code",
		Header: s.Header{Authorization: token},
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

func Raw(filter, projection m.BsonMap, pagination *h.SortPagination, token string) (s.Response, error) {
	proj := m.BsonMap{
		"_id":       1,
		"email":     1,
		"firstName": 1,
		"lastName":  1,
	}
	if len(projection) > 0 {
		proj = projection
	}
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/raw",
		Method: "POST",
		Header: s.Header{Authorization: token},
		Body: m.RawData{
			Data:       filter,
			Projection: &proj,
			Meta:       pagination,
		},
	}

	return request.Consume()
}

func FindOne(filter, projection m.BsonMap, token string) (data Payload, statusCode int, err error) {
	response, err := Raw(filter, projection, nil, token)
	if err != nil {
		return data, statusCode, err
	}

	statusCode = response.StatusCode
	if statusCode == 200 {
		data, err = UnmarshalResponse(response)
	}

	return data, statusCode, err
}

func FindMany(filter, projection m.BsonMap, pagination *h.SortPagination, token string) (data []Payload, statusCode int, err error) {
	response, err := Raw(filter, projection, pagination, token)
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

func RawQuery(queryData m.QueryData, token string) (response s.Response, err error) {
	return (s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/raw-query",
		Method: "POST",
		Header: s.Header{Authorization: token},
		Body:   queryData,
	}).Consume()
}

func TrimMobile(mobileNumber string) string {
	arr := strings.Split(mobileNumber, " ")
	if len(arr) > 0 {
		// trim leading zero
		if len(arr) > 1 { // meaning with country code" +966 xxxxxxx
			arr[1] = strings.TrimLeft(arr[1], "0")
		} else {
			arr[0] = strings.TrimLeft(arr[0], "0")
		}
	}
	return strings.Join(arr, " ")
}

func (data *Payload) UpdateToken(token string) (response s.Response, err error) {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/token",
		Method: "PUT",
		Header: s.Header{Authorization: token},
		Body:   *data,
	}

	response, err = request.Consume()
	if err == nil {
		*data, _ = UnmarshalResponse(response)
	}

	return
}

func Filter(mobileNumber string) (data Payload, err error) {
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/filter?extend=1&mobileNumber=" + url.QueryEscape(mobileNumber),
		Method: "GET",
	}

	response, err := request.Consume()
	if err == nil {
		data, err = UnmarshalResponse(response)
	}

	return
}
