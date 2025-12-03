package cart

import (
	"strings"

	"github.com/kataras/iris/v12"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"

	ctr "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers"
	mod "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/cart"
	o "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/order"
	u "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/user"
	_ "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/views/base"
	_ "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/views/common"
)

func GetUserCart(ctx iris.Context, includeItems bool, doNotClearMenuData ...bool) (mod.Cart, int, error) {
	user := ctx.Values().Get("user").(u.Payload)
	data := mod.Set(user)

	sc, err := data.Get()
	if err != nil {
		return data, sc, err
	}

	if includeItems {
		b := false
		if len(doNotClearMenuData) > 0 {
			b = doNotClearMenuData[0]
		}
		sc, err = data.GetMenuItems(nil, true, b)
	}

	return data, sc, err
}

func ComputeAll(ctx iris.Context, data mod.Cart) *mod.Cart {
	var err error
	temp := o.CheckoutOrder{}
	ctx.ReadQuery(&temp)

	// add as ctx values for validation if paymentId is elligible
	paymentId := temp.PaymentId
	ctx.Values().Set("paymentId", paymentId)

	data, err = ApplyDiscountToCart(ctx, &data)
	if err != nil {
		data.DiscountResult = &mod.DiscountResult{
			DiscountMessage: err.Error(),
		}
	}

	user := ctx.Values().Get("user").(u.Payload)
	isLoyaltyPointsUsed, err := data.ValidateLoyaltyPoints(temp.UserId, user.ProjectId, temp.LoyaltyPoints)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return nil
	}

	// if paymentId is passed or recomputing summary when using loyalty points, do not return cart items anymore
	if paymentId != "" || isLoyaltyPointsUsed {
		data.MenuItems = nil
	}

	return &data
}

// @Summary Get List of Items
// @Description get list of items
// @Tags		base
// @Accept		json
// @Produce		json
// @Param   page	query	int	false	"Page for pagination"
// @Param   limit	query	int	false	"Page Size"
// @Param SampleFilter query base.FilterBaseRequest false "Filter item"
// @Success 200	{object} 	base.BaseListView		"success"
// @Failure 400 {object}  	common.ErrorResponse 	"error"
// @Failure 403 {object}  	common.ErrorResponse 	"forbidden error"
// @Failure 422 {object}  	common.ErrorResponse 	"unprocessable entity error"
// @Router /base [get]
func Get(ctx iris.Context) {
	data, sc, err := GetUserCart(ctx, true)
	if err != nil {
		ctr.ErrorResponse(ctx, sc, err)
		return
	}

	data.ComputeMenuSummary()

	temp := ComputeAll(ctx, data)
	if temp == nil {
		return
	}
	data = *temp

	ctr.SuccessResponse(ctx, data)
}

func GetSupervisors(ctx iris.Context, projectId string, branchId string) (supervisors []u.Payload, sc int, err error) {
	projections := m.HandleProjection(&m.BsonMap{
		"_id":                     1,
		"hasSupervisorValidation": 1,
		"supervisorCode":          1,
		"firstName":               1,
		"lastName":                1,
	})
	where := []string{
		"a.`status` = $status",
		"a.`projectId` = $projectId",
		"b.`projectId` = $projectId",
		"a.`hasSupervisorValidation` = $hasSupervisorValidation",
		"REGEXP_CONTAINS(LOWER(b.`code`), $code)",
	}
	values := m.BsonMap{
		"projectId":               projectId,
		"code":                    "supervisor",
		"hasSupervisorValidation": true,
		"status":                  "ACTIVE",
	}
	branches := []string{branchId}
	if len(branches) > 0 {
		where = append(where, "b.`branchUser` = $branchUser")
		where = append(where, "ANY x IN a.`branches` SATISFIES x IN $branches END")
		values["branchUser"] = true
		values["branches"] = branches
	}
	whereStmt := "WHERE " + strings.Join(where, " AND ")
	sql := strings.Join(
		[]string{
			"SELECT", strings.Join(projections, ", "),
			"FROM",
			"users AS a",
			"INNER JOIN roles as b ON META(b).id = a.`roleId`",
			whereStmt,
			"ORDER BY a.`createdAt` ASC LIMIT 99 OFFSET 0",
		},
		" ",
	)

	response, err := u.RawQuery(m.QueryData{
		Raw:    sql,
		Values: values,
	}, ctx.GetHeader("Authorization"))
	if err != nil {
		return nil, 500, err
	}

	supervisors, err = u.UnmarshalMany(response)
	if err != nil {
		return nil, 500, err
	}

	return
}

func ValidateSupervisor(ctx iris.Context, supervisors []u.Payload, userId, supervisorCode string) bool {
	if supervisorCode == "" {
		// if no supervisors has supervisor validation set to true, just proceed
		if len(supervisors) == 0 {
			return true
		}

		// else return name and _id only
		arr := []u.Payload{}
		for _, s := range supervisors {
			arr = append(arr, u.Payload{
				ID:       s.ID,
				FullName: s.FirstName + " " + s.LastName,
			})
		}
		ctr.SuccessResponse(ctx, m.BsonMap{
			"supervisors":          arr,
			"supervisorValidation": true,
		})
		return false
	}

	if userId == "" {
		ctr.BadRequestError(ctx, nil, h.ErrorsMap["SPV400"])
		return false
	}

	supervisor := u.Payload{}
	for _, s := range supervisors {
		if s.ID == userId {
			supervisor = s
			break
		}
	}

	sc := supervisor.SupervisorCode
	// check if there is set supervisor code first
	if sc == "" { // not set
		ctr.BadRequestError(ctx, nil, h.ErrorsMap["SPVCDE404"])
		return false
	} else if sc != supervisorCode {
		ctr.BadRequestError(ctx, nil, h.ErrorsMap["SPVCDE401"])
		return false
	}

	return true
}

func PasswordValid(ctx iris.Context, cart mod.Cart) bool {
	user := ctx.Values().Get("user").(u.Payload)
	if user.IsKiosk { // if request is from kiosk
		return true // just return true
	}
	// get supervisor full name first
	supervisors, sc, err := GetSupervisors(ctx, user.ProjectId, cart.BranchId)
	if err != nil {
		ctr.ErrorResponse(ctx, sc, err)
		return false
	}

	// then check if password of supervisor is passed
	data := u.LoginPayload{}
	ctx.ReadJSON(&data)

	// if password not passed, return indicator that requires password
	return ValidateSupervisor(ctx, supervisors, data.UserId, data.SupervisorCode)
}

// @Summary Clear cart
// @Description clear cart items
// @Tags		base
// @Accept		json
// @Produce		json
// @Success 200	{object} 	base.BaseListView		"success"
// @Failure 400 {object}  	common.ErrorResponse 	"error"
// @Failure 403 {object}  	common.ErrorResponse 	"forbidden error"
// @Failure 422 {object}  	common.ErrorResponse 	"unprocessable entity error"
func Clear(ctx iris.Context) {
	cart, sc, err := GetUserCart(ctx, false)
	if err != nil {
		ctr.ErrorResponse(ctx, sc, err)
		return
	}

	// check for supervisor password
	pv := PasswordValid(ctx, cart)
	if !pv {
		return
	}

	sc, err = cart.ClearMenuItems()
	if err != nil {
		ctr.ErrorResponse(ctx, sc, err)
		return
	}

	cart.ComputeMenuSummary()

	ctr.SuccessResponse(ctx, cart)
}
