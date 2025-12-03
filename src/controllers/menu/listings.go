package menu

import (
	"github.com/kataras/iris/v12"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"

	ctr "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers"
	c "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/cart"
	u "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/user"
)

func list(ctx iris.Context, collection string) {
	user := ctx.Values().Get("user").(u.Payload)
	branches := user.GetBranchesStringArray()
	branchId := ""
	if len(branches) > 0 {
		branchId = branches[0]
	}

	pagination := h.SortPagination{}
	err := ctx.ReadQuery(&pagination)
	if err != nil {
		ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
		return
	}
	orderStatuses := []string{"order_complete"}
	checkSql := ""
	switch collection {
	case "tables":
		checkSql = "AND tableId = META(a).id"
	case "waiters":
		checkSql = "AND waiterId = META(a).id"
		orderStatuses = append(orderStatuses, "order_served")
	}
	letStmt := "LET `occupiedBy` = (SELECT `trackingNumber` FROM kitchen_orders as b " +
		"LET `trackingNumber` = (SELECT c.`trackingNumber`FROM orders as c WHERE META(c).id = b.`orderId` LIMIT 1)[0].`trackingNumber` " +
		"WHERE b.`projectId` = $projectId AND b.`branchId` = $branchId AND status NOT IN $orderStatuses " + checkSql + " ORDER BY b.`updatedAt` DESC LIMIT 99) "
	if collection == "order_types" {
		// just empty let statement
		letStmt = ""
	}

	sqlStmt := "SELECT a.`_id`, a.`name`, `occupiedBy` " +
		"FROM " + collection + " AS a " +
		letStmt +
		"WHERE a.`projectId` = $projectId AND a.`status` = $status " +
		"AND ANY x IN a.`branchIds` SATISFIES x = $branchId END " +
		"ORDER BY a.`createdAt` ASC LIMIT 999"
	data := []m.BsonMap{}
	response, err := c.RawQuery(m.QueryData{
		Raw: sqlStmt,
		Values: m.BsonMap{
			"projectId":     user.ProjectId,
			"status":        "ACTIVE",
			"branchId":      branchId,
			"orderStatuses": orderStatuses,
		},
	})
	if err != nil {
		ctr.InternalServerError(ctx, err)
		return
	}
	h.Copy(response.Data, &data)
	for i := range data {
		if collection != "order_types" {
			isOccupied := false
			if val, ok := data[i]["occupiedBy"]; ok {
				arr := []m.BsonMap{}
				h.Copy(val, &arr)
				if len(arr) > 0 {
					isOccupied = true
				}
			}
			data[i]["isOccupied"] = isOccupied
		}
	}

	ctx.StatusCode(response.StatusCode)
	ctx.JSON(iris.Map{"data": data})
}

func GetOrderTypes(ctx iris.Context) {
	list(ctx, "order_types")
}

func GetTables(ctx iris.Context) {
	list(ctx, "tables")
}

func GetWaiters(ctx iris.Context) {
	list(ctx, "waiters")
}
