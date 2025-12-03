package kitchen_order

import (
	"errors"
	"time"

	"github.com/kataras/iris/v12"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"

	c "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers"
	mod "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/kitchen_order"
	o "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/order"
	prj "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/project"
	u "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/user"
	_ "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/views/base"
	_ "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/views/common"
)

// @Summary Get List of KitchenOrders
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
func List(ctx iris.Context) {
	user := ctx.Values().Get("user").(u.Payload)
	// get query filter first for transactionType and status
	temp := mod.KitchenOrder{}
	err := ctx.ReadQuery(&temp)
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}
	// set projectId and branchId
	ct := mod.Set(user)
	temp.ProjectId = ct.ProjectId
	temp.BranchId = ct.BranchId

	sp := h.SortPagination{}
	err = ctx.ReadQuery(&sp)
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}

	search := ctx.Request().URL.Query().Get("search")
	filter := mod.SetSearchPayload(search, temp, false)

	data, sc, err := mod.ListV2(filter, nil, &sp)
	if err != nil {
		c.ErrorResponse(ctx, sc, err)
		return
	}

	mod.AppendCustomers(&data)

	c.SuccessResponseWithMeta(ctx, data, sp)
}

func Show(ctx iris.Context) {
	// get branch base info
	ID := ctx.Params().Get("ID")
	data, sc, err := mod.GetById(ID)
	if err != nil {
		c.ErrorResponse(ctx, sc, err)
		return
	}

	arr := []mod.KitchenOrder{data}
	mod.AppendCustomers(&arr)
	data = arr[0]

	c.SuccessResponse(ctx, data)
}

// @Summary Add KitchenOrder
// @Description add KitchenOrder
// @Tags		cart
// @Accept		json
// @Produce		json
// @Param SampleRequest body cv.AddKitchenOrderRequest true "Create KitchenOrder"
// @Success 200 {object}	cv.KitchenOrderView			"success"
// @Failure 500 {object}  	common.ErrorResponse 	"error"
// @Router /kitchen-orders [post]
func Add(ctx iris.Context) {
	user := ctx.Values().Get("user").(u.Payload)
	bid := mod.Set(user).BranchId                // need to get current branchId first
	user, _ = u.GetUserById(ctx, user.ID, false) // get user first and last name
	data := mod.Set(user)
	// then reset
	data.BranchId = bid
	err := ctx.ReadJSON(&data)
	if err != nil {
		c.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

	err = data.Insert()
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}

	c.SuccessResponse(ctx, nil)
}

// @Summary Update KitchenOrder
// @Description update KitchenOrder
// @Tags		cart
// @Accept		json
// @Produce		json
// @Param SampleRequest body cv.AddKitchenOrderRequest true "Create KitchenOrder"
// @Success 200 {object}	cv.KitchenOrderView			"success"
// @Failure 500 {object}  	common.ErrorResponse 	"error"
// @Router /kitchen-orders [put]
func Update(ctx iris.Context) {
	ID := ctx.Params().Get("ID")
	ud := mod.UpdateData{ID: ID}
	err := ctx.ReadJSON(&ud)
	if err != nil {
		c.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

	// ensure that only table id and waiter id can be updated
	data := mod.KitchenOrder{
		ID:       ID,
		TableId:  ud.TableId,
		WaiterId: ud.WaiterId,
	}
	err = data.Update()
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}

	c.SuccessResponse(ctx, nil)
}

// @Summary Update KitchenOrder
// @Description update KitchenOrder
// @Tags		cart
// @Accept		json
// @Produce		json
// @Param SampleRequest body cv.AddKitchenOrderRequest true "Create KitchenOrder"
// @Success 200 {object}	cv.KitchenOrderView			"success"
// @Failure 500 {object}  	common.ErrorResponse 	"error"
// @Router /kitchen-orders [put]
func Move(ctx iris.Context) {
	user := ctx.Values().Get("user").(u.Payload)
	ID := ctx.Params().Get("ID")
	data := mod.UpdateData{ID: ID}
	err := ctx.ReadJSON(&data)
	if err != nil {
		c.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}

	items := data.Items

	temp, sc, err := mod.GetById(ID)
	if err != nil {
		c.ErrorResponse(ctx, sc, err)
		return
	}
	process := temp.Workflow

	// get status
	workflow := prj.GetProjectWorkflow(user.ProjectId, ctx.GetHeader("Authorization"), process)
	if workflow == nil {
		c.InternalServerError(ctx, nil, h.ErrorsMap["WRKFLW500"])
		return
	}

	transitions := workflow.Transitions
	adminStatuses := workflow.AdminTranslations
	storefrontStatuses := workflow.StorefrontTranslations
	nextStatuses := transitions[temp.Status]
	currentStatus := temp.Status
	nextStatus := currentStatus
	nextStatusesLen := len(nextStatuses)
	if nextStatusesLen > 0 {
		nextStatus = nextStatuses[nextStatusesLen-1] // used the last transition status as next status
	}

	originalItems := temp.Items

	proceedToNextStatus := true
	now := time.Now()
	if len(items) > 0 {
		// update first the specific items to its next status
		for _, i := range items {
			arr := transitions[originalItems[i].Status]
			newStatus := originalItems[i].Status
			if len(arr) > 0 {
				newStatus = arr[len(arr)-1]
			}
			if newStatus == o.OrderComplete && !h.IsTrue(temp.IsPaid) {
				c.ErrorResponse(ctx, iris.StatusBadRequest, errors.New("order not yet paid"))
				return
			}
			if newStatus == o.Preparing { // if will set to preparing, set start time
				if originalItems[i].PreparationTime != 0 {
					originalItems[i].StartTime = &now
				}
			}
			originalItems[i].Status = newStatus
			originalItems[i].DisplayStatus = adminStatuses[newStatus]
			// if next status of the specific menu will be order_complete or payment_received (if unpaid)
			// if o.ProhibitedNextStatus[newStatus] && newStatus != nextStatus {
			// }
		}

		for i := range originalItems {
			if originalItems[i].Status == currentStatus { // if any of the current items is still the same as the current main order status,
				proceedToNextStatus = false //  do not update the status of the main order
				break
			}
		}
		// then check if all items are already set to next status
	} else { // if no specific items were to set to next status, update all items' status to nextStatus
		for i := range originalItems {
			arr := transitions[originalItems[i].Status]
			newStatus := originalItems[i].Status
			if len(arr) > 0 {
				newStatus = arr[len(arr)-1]
			}
			// check if the next status of each item is same with the overall next status
			// this is to prevent reverting the status if already 2 or more statuses ahead
			if newStatus == nextStatus {
				originalItems[i].Status = nextStatus
				originalItems[i].DisplayStatus = adminStatuses[nextStatus]
			}
			if nextStatus == o.Preparing { // if will set to preparing, set all items start time
				if originalItems[i].PreparationTime != 0 {
					originalItems[i].StartTime = &now
				}
			}
		}
	}

	temp.Items = originalItems // always update the items
	if proceedToNextStatus {
		temp.Status = nextStatus
		temp.DisplayStatus = adminStatuses[nextStatus]
		switch nextStatus {
		case o.Preparing:
			// temp.StartTime = &now
		case o.OrderServed, o.PickedUp:
			temp.OrderServedAt = &now
		case o.OrderComplete: // disallow update if next status will be order complte and not yet paid
			if !h.IsTrue(temp.IsPaid) {
				c.ErrorResponse(ctx, iris.StatusBadRequest, errors.New("order not yet paid"))
				return
			}
		}
	}

	err = temp.Update()
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}

	if proceedToNextStatus && currentStatus != nextStatus { // if there is status change
		user := ctx.Values().Get("user").(u.Payload)
		go o.UpdateOrderStatus(temp.OrderId, o.OrderStatusLog{
			Status:           nextStatus,
			AdminStatus:      adminStatuses[nextStatus],
			StorefrontStatus: storefrontStatuses[nextStatus],
			UpdatedBy:        user.ID,
		})
	}

	getKanban(ctx, "")
}

func getKanban(ctx iris.Context, search string) {
	user := ctx.Values().Get("user").(u.Payload)
	// get query filter first for transactionType and status
	temp := mod.KitchenOrder{}
	err := ctx.ReadQuery(&temp)
	if err != nil {
		c.InternalServerError(ctx, err)
		return
	}
	// set projectId and branchId
	ct := mod.Set(user)
	temp.ProjectId = ct.ProjectId
	temp.BranchId = ct.BranchId

	filter := mod.SetSearchPayload(search, temp, false)
	arr, sc, err := mod.ListV2(filter, m.BsonMap{
		"_id":           1,
		"status":        1,
		"displayStatus": 1,
		"items":         1,
		"createdAt":     1,
		"updatedAt":     1,
		"workflow":      1,
		"orderServedAt": 1,
		"orderId":       1,
	}, &h.SortPagination{
		SortBy:    "createdAt",
		SortOrder: "asc",
		Limit:     1000,
	})
	if err != nil {
		c.ErrorResponse(ctx, sc, err)
		return
	}

	data := map[string]mod.StatusMap{}
	if temp.Workflow != "" {
		statusMap := map[string][]mod.KitchenOrder{}
		workFlowMap := map[string]*prj.Workflow{}
		for _, a := range arr {
			status := a.Status
			if status != "" {
				// get the total prep time
				items := a.Items
				totalPrep := 0.0
				for i, item := range items {
					prepTime := h.GetMonetaryValue(item.PreparationTime)
					items[i].PreparationTime = prepTime
					totalPrep += prepTime
				}
				a.TotalPreparationTime = h.GetMonetaryValue(totalPrep)
				switch status {
				case o.Preparing, o.Delayed:
					// get status translation
					process := a.Workflow
					workflow := workFlowMap[process]
					if workflow == nil {
						workflow = prj.GetProjectWorkflow(user.ProjectId, ctx.GetHeader("Authorization"), process)
						if workflow == nil {
							c.InternalServerError(ctx, nil, h.ErrorsMap["WRKFLW500"])
							return
						}
						workFlowMap[process] = workflow
					}

					adminStatuses := workflow.AdminTranslations
					storefrontStatuses := workflow.StorefrontTranslations
					// if current status is delayed, update the lapsed time and delayedTime;
					// if current status is still preparing. check if items is for delayed
					delayedCount := 0
					for i, item := range items {
						prepTime := item.PreparationTime
						if prepTime > 0 && item.StartTime == nil { // if start time is not set, set to updateAt of the whole order
							items[i].StartTime = a.UpdatedAt
						}
						lapsedTime := items[i].GetLapsedDuration()
						if prepTime != 0 && lapsedTime > item.PreparationTime {
							items[i].Status = o.Delayed
							items[i].DisplayStatus = adminStatuses[o.Delayed]
							items[i].LapsedTime = lapsedTime
							items[i].DelayedTime = h.GetMonetaryValue(lapsedTime - prepTime)
							delayedCount++
						}
					}

					a.Items = items

					if delayedCount > 0 {
						nextStatus := o.Delayed
						a.Status = nextStatus
						a.DisplayStatus = adminStatuses[nextStatus]

						// need to update whether the main status is updated or not
						// the one to be updated here are the items
						go a.Update()

						// if status is not yet set to delayed, update the main transaction order
						user := ctx.Values().Get("user").(u.Payload)
						go func(user u.Payload, a mod.KitchenOrder) {
							ord, _, err := o.FindOne(m.BsonMap{"_id": a.OrderId}, m.BsonMap{"status": 1})
							if err == nil && ord.Status != o.Delayed {
								o.UpdateOrderStatus(a.OrderId, o.OrderStatusLog{
									Status:           nextStatus,
									AdminStatus:      adminStatuses[nextStatus],
									StorefrontStatus: storefrontStatuses[nextStatus],
									UpdatedBy:        user.ID,
								})
							}
						}(user, a)
						status = nextStatus // set status to delayed to include in delayed column
					}

				}

				statusMap[status] = append(statusMap[status], a)
			}
		}
		for status, items := range statusMap {
			data[status] = mod.StatusMap{
				Count: len(items),
				Items: items,
			}
		}
	}

	data["all"] = mod.StatusMap{Count: len(arr)} // set all data

	c.SuccessResponse(ctx, data)
}

// @Summary Get KitchenOrders in kanban format
// @Description get kitchen orders in kanbanformat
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
func GetKanban(ctx iris.Context) {
	getKanban(ctx, ctx.Request().URL.Query().Get("search"))
}
