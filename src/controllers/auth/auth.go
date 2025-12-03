package user

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/kataras/iris/v12"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"
	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
	c "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers"
	hlp "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/helpers"
	b "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/branch"
	crt "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/cart"
	cust "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/customer"
	dc "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/data_counter"
	d "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/device"
	o "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/order"
	prj "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/project"
	r "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/role"
	u "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/user"
	z "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/zatca"
)

const (
	module = "auth"
)

func Forward(ctx iris.Context) {
	ctx.Params().Set("module", module)
	c.ForwardRequest(ctx)
}

// @Summary Verify retail user role
// @Description return if role is valid
// @Tags		auth
// @Accept		json
// @Produce		json
// @Success 200	{object} 	base.BaseView		    "success"
// @Failure 500 {object}  	common.ErrorResponse 	"internal server error"
// @Failure 400 {object}  	common.ErrorResponse 	"bad request error"
// @Failure 404 {object}	common.ErrorResponse 	"not found error"
// @Router /auth/verify [post]
func Verify(ctx iris.Context) {
	ctx.Params().Set("module", module)
	data := u.Payload{}
	err := ctx.ReadJSON(&data)

	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}

	// add is retail flag
	data.IsRetail = true

	request := c.GetRequest(ctx)
	request.Body = data
	response, err := c.ProcessRequest(ctx, request)
	if err != nil {
		return
	}

	ctx.StatusCode(response.StatusCode)
	ctx.JSON(response)
}

func checkUserStoreCode(user u.Payload, storeCode string) error {
	if h.IsTrue(user.ChangePassword) {
		return nil
	}

	userBranches := []b.Branch{}
	bytes, err := json.Marshal(user.Branches)
	if err != nil {
		return err
	}
	err = json.Unmarshal(bytes, &userBranches)
	if err != nil {
		return err
	}

	for i := range userBranches {
		if strings.EqualFold(userBranches[i].StoreCode, storeCode) {
			return nil
		}
	}

	return errors.New("RUSC403")
}

func processStoreCode(ctx iris.Context, user u.Payload, storeCode string) (u.Payload, bool) {
	// check if user valid store code
	err := checkUserStoreCode(user, storeCode)
	if err != nil {
		errData, ok := h.ErrorsMap[err.Error()]
		if ok {
			c.BadRequestError(ctx, nil, errData)
			return user, false
		} else {
			c.InternalServerError(ctx, err)
			return user, false
		}
	}

	data := crt.Set(user)
	// clear cart first
	data.Clear()
	data.ClearMenuItems()

	token := user.Token
	// initiate order invoice data counters
	(&dc.DataCounter{
		Model:     dc.OrderInvoice,
		Value:     1,
		Increment: 1,
	}).Initiate(token)

	// initiate customer data counters
	(&dc.DataCounter{
		Model:     dc.Customer,
		Value:     10,
		Increment: 1,
	}).Initiate(token)

	// initiate loyalty membership data counters
	(&dc.DataCounter{
		Model:     dc.LoyaltyMembership,
		Value:     1000000000,
		Increment: 1,
	}).Initiate(token)

	// initiate devices data counters
	(&dc.DataCounter{
		Model:     dc.Device,
		Value:     1000,
		Increment: 1,
	}).Initiate(token)

	// initiate order data counters for 2 days
	o.InitiateDailyOrderCounters(token)

	// // initiate debit notice data counters
	(&dc.DataCounter{
		Model:     dc.DebitNotice,
		Value:     1,
		Increment: 1,
	}).Initiate(token)

	// initiate credit notice data counters
	(&dc.DataCounter{
		Model:     dc.CreditNotice,
		Value:     1,
		Increment: 1,
	}).Initiate(token)

	// set default project logo
	proj := user.ProjectDetails
	proj.LogoUrl = hlp.GetProjectLogo(*proj)
	user.ProjectDetails = proj

	pid := user.ProjectId
	// delete other project workflows
	prj.DeleteProjectWorkflow(pid, "verified-order", token)
	// prj.DeleteProjectWorkflow(user.ProjectId, "order", token)

	// check if there is already a walk in customer
	customer, _, err := cust.Filter(m.BsonMap{
		"projectId": pid,
		"email":     u.DefaultCustomerEmail,
	}, m.BsonMap{
		"_id":       1,
		"authId":    "a.`authId` AS `email`",
		"firstName": 1,
		"lastName":  1,
	}, nil)
	if err == nil {
		disabled := false
		if customer.ID == "" {
			customer = cust.Payload{
				Status:          "ACTIVE",
				FirstName:       "Walk In",
				LastName:        "Customer",
				Email:           u.DefaultCustomerEmail,
				GoogleEmail:     &disabled,
				ModifiedByEmail: user.Email,
				ProjectId:       pid,
			}
			customer.Insert()
		}
	}

	// clear other data since not needed
	// user.Modules = nil
	user.RoleId = ""
	user.GoogleEmail = nil

	return user, true
}

// @Summary Retail user login
// @Description return token data for successful login
// @Tags		auth
// @Accept		json
// @Produce		json
// @Success 200	{object} 	base.BaseView		    "success"
// @Failure 500 {object}  	common.ErrorResponse 	"internal server error"
// @Failure 422 {object}  	common.ErrorResponse 	"unprocessable entity error"
// @Failure 400 {object}  	common.ErrorResponse 	"bad request error"
// @Failure 404 {object}	common.ErrorResponse 	"not found error"
// @Router /auth/login [post]
func Login(ctx iris.Context) {
	ctx.Params().Set("module", module)
	data := u.LoginPayload{}
	err := ctx.ReadJSON(&data)
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}

	// validate errors
	errors := h.Validate(data, "json")
	if len(errors) > 0 {
		c.BadRequestError(ctx, errors, h.ErrorsMap["RSG422"])
		return
	}

	// add is retail flag
	data.IsRetail = true

	request := c.GetRequest(ctx)
	request.Body = data
	response, err := c.ProcessRequest(ctx, request)
	if err != nil {
		return
	}

	go func(email string, response s.Response) {
		message := response.Message
		if message == "TMP498" { // if expired temporary password, send new temporary password
			errs := response.Errors
			if len(errs) > 0 {
				tp := errs[0] // index 0 must be the new generated temnporary password
				mod := "users"
				// get user data
				request := s.Request{
					Uri:    strings.Join([]string{cfg.Services[mod], "api", "v1", mod, "filter"}, "/") + "?extend=1&authId=" + email,
					Method: iris.MethodGet,
				}
				response, err := request.Consume()
				if err == nil && response.StatusCode == iris.StatusOK {
					// set the temporary password to be used for email sending
					p := u.Payload{}
					p.Unmarshal(response)
					p.TemporaryPassword = tp
					response.Data = p

					// send email if temporary password is returned
					u.SendTemporaryPassword(response)
				}

			}

		}
	}(data.Email, response)

	if response.Message == "TMP498" { // if expired temporary password, remove the errors or the generated new temp password from return
		response.Errors = nil
	}

	sc := response.StatusCode
	if sc == iris.StatusOK {
		user := u.Payload{}
		user.Unmarshal(response)

		user, success := processStoreCode(ctx, user, data.StoreCode)
		if !success {
			return
		}
		response.Data = user // reassign
	}

	ctx.StatusCode(sc)
	ctx.JSON(response)
}

func loginMobile(ctx iris.Context, data u.LoginPayload, willOnboardZatca bool, returnUserOnly bool) {
	// add is retail flag
	data.IsRetail = true

	// remove 0 prefix on main mobile number
	data.MobileNumber = u.TrimMobile(data.MobileNumber)

	request := c.GetRequest(ctx)
	request.Body = data
	response, err := c.ProcessRequest(ctx, request)
	if err != nil {
		return
	}

	sc := response.StatusCode
	if sc == iris.StatusOK {
		user := u.Payload{}
		user.Unmarshal(response)

		storeCode := data.StoreCode
		token := user.Token
		if token != "" && storeCode != "" {
			user, success := processStoreCode(ctx, user, storeCode)
			if !success {
				return
			}

			if willOnboardZatca {
				// will have to check if zatca is enabled in project details
				project := user.ProjectDetails
				pid := project.ID

				// if zatca is enabled, get list of devices of the project
				if h.IsTrue(project.IsZatcaEnabled) {
					branches := user.GetBranches()
					devices, statusCode, err := d.FindMany(
						m.BsonMap{
							"projectId":        pid,
							"branchId":         branches[0].ID, // always have value since already gone thru processStoreCode
							"status":           "ACTIVE",
							"isCurrentlyInUse": false,
							"isOnboarded":      true,
						},
						m.BsonMap{
							"_id":                 1,
							"assetTrackingNumber": 1,
						},
						&h.SortPagination{Limit: 999},
					)
					if err != nil {
						c.ReturnError(ctx, statusCode, err, nil)
						return
					}
					user.Devices = devices

					// process only if both are passed, meaning there is already set before
					atn := data.AssetTrackingNumber
					sn := data.SerialNumber
					if atn != "" && sn != "" {
						// onboard zatca if device is not yet onboarded
						device, zresponse, err := z.Onboard(user, token, z.CsrData{
							AssetTrackingNumber: atn,
							SerialNumber:        sn,
							Otp:                 data.DeviceOtp,
						})
						sc := zresponse.StatusCode
						if err != nil && sc == 0 { // not yet sent to media service
							c.ErrorResponse(ctx, iris.StatusInternalServerError, err)
							return
						}
						if sc != iris.StatusOK {
							if sc != iris.StatusInternalServerError {
								ctx.StatusCode(sc)
								ctx.JSON(zresponse)
								return
							}
							c.ErrorResponse(ctx, iris.StatusInternalServerError, errors.New("failed to onboard device to ZATCA. Please contact the administrator"))
							return
						}

						deviceId := device.ID
						if deviceId == nil {
							if atn != "" && sn != "" {
								c.UnauthorizedError(ctx, h.GetError("DVC401"))
								return
							}
						}

						// update token to include the deviceId
						deviceIdStr := deviceId.(string)
						user, sc, err = o.AddDeviceIdToToken(token, deviceIdStr, device.AssetTrackingNumber, device.SerialNumber)
						if err != nil {
							c.ErrorResponse(ctx, sc, err)
							return
						}
					}
				}
			}

			if returnUserOnly { // used for supervisor login
				// projectDetails := user.ProjectDetails
				// if projectDetails != nil {
				// 	// if restaurant management is not enabled, reject login
				// 	if projectDetails.IndustryType == "Food and Beverages" && projectDetails.SubscriptionType != "Premium" {
				// 		c.ReturnError(ctx, iris.StatusUnauthorized, errors.New("unauthorized"), h.GetError("RLE401"))
				// 		return
				// 	}
				// }
				user.Token = ""
				// user.ProjectDetails = nil
				user.Modules = nil
			}

			response.Data = user // reassign
		}
	}

	ctx.StatusCode(sc)
	ctx.JSON(response)
}

// @Summary Retail user login using mobile number
// @Description return token data for successful login
// @Tags		auth
// @Accept		json
// @Produce		json
// @Success 200	{object} 	base.BaseView		    "success"
// @Failure 500 {object}  	common.ErrorResponse 	"internal server error"
// @Failure 422 {object}  	common.ErrorResponse 	"unprocessable entity error"
// @Failure 400 {object}  	common.ErrorResponse 	"bad request error"
// @Failure 404 {object}	common.ErrorResponse 	"not found error"
// @Router /auth/login/mobile [post]
func LoginMobile(ctx iris.Context) {
	ctx.Params().Set("module", module)
	data := u.LoginPayload{}
	err := ctx.ReadJSON(&data)
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}

	loginMobile(ctx, data, true, false)
}

// @Summary Retail supervisorlogin using mobile number
// @Description return token data for successful login
// @Tags		auth
// @Accept		json
// @Produce		json
// @Success 200	{object} 	base.BaseView		    "success"
// @Failure 500 {object}  	common.ErrorResponse 	"internal server error"
// @Failure 422 {object}  	common.ErrorResponse 	"unprocessable entity error"
// @Failure 400 {object}  	common.ErrorResponse 	"bad request error"
// @Failure 404 {object}	common.ErrorResponse 	"not found error"
// @Router /auth/login/supervisor [post]
func LoginSupervisor(ctx iris.Context) {
	ctx.Params().Set("module", module)
	data := u.LoginPayload{}
	err := ctx.ReadJSON(&data)
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}

	// check if credentials is supervisor
	user, err := u.Filter(u.TrimMobile(data.MobileNumber))
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}

	if user.ID == "" || user.RoleCode != r.SupervisorCode {
		c.ReturnError(ctx, iris.StatusUnauthorized, errors.New("unauthorized"), h.GetError("RLE401"))
		return
	}

	urlStr := ctx.Request().URL.Path
	urlStr = strings.Replace(urlStr, "supervisor", "mobile", 1) // replace to trigger
	ctx.Request().URL.Path = urlStr

	loginMobile(ctx, data, false, true)
}

// @Summary Retail user request to change password
// @Description send email with temporary password and return a successful response
// @Tags		auth
// @Accept		json
// @Produce		json
// @Success 200	{object} 	base.BaseView		    "success"
// @Failure 500 {object}  	common.ErrorResponse 	"internal server error"
// @Failure 400 {object}  	common.ErrorResponse 	"bad request error"
// @Failure 422 {object}  	common.ErrorResponse 	"unprocessable entity error"
// @Router /auth/forgot-password [post]
func ForgotPassword(ctx iris.Context) {
	ctx.Params().Set("module", module)
	data := u.ForgotPasswordPayload{}
	err := ctx.ReadJSON(&data)
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}

	// validate errors
	errors := h.Validate(data, "json")
	if len(errors) > 0 {
		c.BadRequestError(ctx, errors, h.ErrorsMap["RSG422"])
		return
	}

	// add is retail flag
	data.IsRetail = true

	request := c.GetRequest(ctx)
	request.Body = data
	response, err := c.ProcessRequest(ctx, request)
	if err != nil {
		return
	}

	// send email if temporary password is returned
	go u.SendTemporaryPassword(response, "CMS_FORGOT_PASSWORD")

	sc := response.StatusCode
	if sc == iris.StatusOK { // if successfully regenerated new temporary password, do not return response data anymore
		response.Data = nil
	}

	ctx.StatusCode(response.StatusCode)
	ctx.JSON(response)
}

// @Summary Retail user set new password
// @Description send email about new password and return a successful response
// @Tags		auth
// @Accept		json
// @Produce		json
// @Success 200	{object} 	base.BaseView		    "success"
// @Failure 500 {object}  	common.ErrorResponse 	"internal server error"
// @Failure 400 {object}  	common.ErrorResponse 	"bad request error"
// @Failure 422 {object}  	common.ErrorResponse 	"unprocessable entity error"
// @Router /auth/forgot-password [post]
func SetPassword(ctx iris.Context) {
	ctx.Params().Set("module", module)
	data := u.SetPasswordData{}
	err := ctx.ReadJSON(&data)
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}

	// validate errors
	errors := h.Validate(data, "json")
	if len(errors) > 0 {
		c.BadRequestError(ctx, errors, h.ErrorsMap["RSG422"])
		return
	}

	// add is retail flag
	data.IsRetail = true

	request := c.GetRequest(ctx)
	request.Body = data
	response, err := c.ProcessRequest(ctx, request)
	if err != nil {
		return
	}

	go u.SendSuccessfulPasswordSetting(response, "CUSTOMER_FORGOT_PASSWORD_SUCCESS")

	sc := response.StatusCode
	if sc == iris.StatusOK { // do not return response data anymore
		response.Data = nil
	}

	ctx.StatusCode(response.StatusCode)
	ctx.JSON(response)
}

// @Summary Get Device by ID
// @Description checker if device is paired or not
// @Tags		auth
// @Accept		json
// @Produce		json
// @Success 200	{object} 	base.BaseView		    "success"
// @Failure 500 {object}  	common.ErrorResponse 	"internal server error"
// @Failure 400 {object}  	common.ErrorResponse 	"bad request error"
// @Failure 422 {object}  	common.ErrorResponse 	"unprocessable entity error"
// @Router /auth/device/{deviceId} [get]
func GetDevice(ctx iris.Context) {
	deviceId := ctx.Params().Get("deviceId")

	// get device data first
	device, _, err := d.FindOne(m.BsonMap{"_id": deviceId}, m.BsonMap{
		"isCurrentlyInUse": 1,
	})
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}

	c.SuccessResponse(ctx, device)
}

// @Summary Set Device Id for te token
// @Description after logging in and selecting a device, pair it with it
// @Tags		auth
// @Accept		json
// @Produce		json
// @Success 200	{object} 	base.BaseView		    "success"
// @Failure 500 {object}  	common.ErrorResponse 	"internal server error"
// @Failure 400 {object}  	common.ErrorResponse 	"bad request error"
// @Failure 422 {object}  	common.ErrorResponse 	"unprocessable entity error"
// @Router /auth/device/{deviceId} [put]
func SetDevice(ctx iris.Context) {
	user := ctx.Values().Get("user").(u.Payload)
	deviceId := ctx.Params().Get("deviceId")

	// get device data first
	device, _, err := d.FindOne(m.BsonMap{"_id": deviceId}, m.BsonMap{
		"projectId":           1,
		"branchId":            1,
		"isCurrentlyInUse":    1,
		"isOnboarded":         1,
		"assetTrackingNumber": 1,
		"serialNumber":        1,
	})
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}

	// validate if under project and branch of ther user
	branches := user.GetBranchesStringArray()
	if device.ProjectId != user.ProjectId || (len(branches) > 0 && branches[0] != device.BranchId) {
		c.ReturnError(ctx, iris.StatusBadRequest, nil, h.GetError("DVC400"))
		return
	}

	// validate if already in use
	if h.IsTrue(device.IsCurrentlyInUse) {
		c.ReturnError(ctx, iris.StatusConflict, nil, h.GetError("DVC409"))
		return
	}

	// on board if not yet
	token := ctx.GetHeader("Authorization")
	var sc int
	if !h.IsTrue(device.IsOnboarded) {
		// onboard zatca if device is not yet onboarded
		_, zresponse, err := z.Onboard(user, token, z.CsrData{
			AssetTrackingNumber: device.AssetTrackingNumber,
			SerialNumber:        device.SerialNumber,
		})
		sc = zresponse.StatusCode
		if err != nil && sc == 0 { // not yet sent to media service
			c.ErrorResponse(ctx, iris.StatusInternalServerError, err)
			return
		}
		if sc != iris.StatusOK {
			if sc != iris.StatusInternalServerError {
				ctx.StatusCode(sc)
				ctx.JSON(zresponse)
				return
			}
			c.ErrorResponse(ctx, iris.StatusInternalServerError, errors.New("failed to onboard device to ZATCA. Please contact the administrator"))
			return
		}
	}

	// update token to use the deviceId for checkouts
	user, sc, err = o.AddDeviceIdToToken(token, deviceId, device.AssetTrackingNumber, device.SerialNumber)
	if err != nil {
		c.ErrorResponse(ctx, sc, err)
		return
	}

	if sc == iris.StatusOK {
		// mark the device as currently in use
		(&d.Device{ID: deviceId, IsCurrentlyInUse: &d.InUse}).Save()

		c.SuccessResponse(ctx, user)
		return
	}

	c.InternalServerError(ctx, nil) // return 500 if updating token is not success
}
