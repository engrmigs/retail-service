package kiosk

import (
	"strings"

	"github.com/google/uuid"
	"github.com/kataras/iris/v12"

	gcc "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/config"
	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"

	ctr "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/controllers"
	c "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/cart"
	o "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/order"
	p "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/permission"
	prj "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/project"
	t "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/table"
	u "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/user"
)

func Authorize(ctx iris.Context) {
	generateToken := false
	projectId, branchId, tableId, tableName, prefix := "", "", "", "", "website-"

	token := strings.TrimPrefix(ctx.GetHeader("authorization"), "Bearer ") // need to trim Bearer prefix
	if token == "" {                                                       // if no token is passed
		// check payload for projectId and branchId
		data := t.Table{}
		err := ctx.ReadJSON(&data)
		if err != nil {
			ctr.ErrorResponse(ctx, iris.StatusBadRequest, err)
			return
		}
		projectId = data.ProjectId
		branchId = data.BranchId
		// validate if projectId and branchId are passed
		if projectId == "" || branchId == "" {
			ctr.ReturnError(ctx, iris.StatusUnauthorized, err, h.GetError("KSKQRC401"))
			return
		}

		generateToken = true
		prefix = "kiosk-"
	} else {
		// Validate the token
		jwt := h.JWTData{
			SignedJWT:   token,
			PEMFilename: gcc.Conf.FileName + "_public_key",
		}
		err := jwt.ValidateJWT()
		if err != nil {
			ctr.ReturnError(ctx, iris.StatusUnauthorized, err, h.GetError("KSKQRC401"))
			return
		}
		data := h.Token{}
		h.Copy(jwt.Claims, &data)
		// get token data
		table := t.Table{}
		h.Copy(data.Body, &table)
		tid := table.ID
		branchId = table.BranchId
		if tid == nil || branchId == "" {
			ctr.ReturnError(ctx, iris.StatusUnauthorized, nil, h.GetError("KSKQRC401"))
			return
		}

		// then check if table exists and if qr is active
		tbl, sc, err := t.FindOne(m.BsonMap{"_id": tid, "status": "ACTIVE"}, m.BsonMap{"projectId": 1, "name": 1, "qrCodes": 1})
		if err != nil {
			ctr.ReturnError(ctx, sc, err, h.GetError("KSKQRC401"))
			return
		}
		qrCodes := tbl.QrCodes
		if len(qrCodes) == 0 {
			ctr.ReturnError(ctx, iris.StatusConflict, nil, h.GetError("KSKQRC401"))
			return
		}
		for _, qr := range qrCodes {
			if qr.BranchId == branchId {
				if qr.Status != "ACTIVE" {
					ctr.ReturnError(ctx, iris.StatusConflict, nil, h.GetError("KSKQRC404"))
					return
				}
				break
			}
		}

		projectId = tbl.ProjectId
		// check if there is already confirmed order under the table
		response, err := c.RawQuery(m.QueryData{
			Raw: "SELECT META(a).id as `_id` FROM kitchen_orders as a WHERE a.`projectId` = $projectId AND a.`branchId` = $branchId AND status != $orderStatus AND tableId = $_id ORDER BY a.`updatedAt` DESC LIMIT 1",
			Values: m.BsonMap{
				"_id":         tid,
				"projectId":   projectId,
				"status":      "ACTIVE",
				"branchId":    branchId,
				"orderStatus": o.OrderComplete,
			},
		})
		if err != nil {
			ctr.InternalServerError(ctx, err)
			return
		}

		arr := []t.Table{} // use table as holder since wil only return _id
		h.Copy(response.Data, &arr)
		if len(arr) > 0 { // meaning there is exisiting
			ctr.ReturnError(ctx, iris.StatusConflict, nil, h.GetError("KSKQRC409"))
			return
		}

		generateToken = true
		tableId = tid.(string)
		tableName = tbl.Name
	}

	if generateToken {
		payload := u.Payload{
			ID:        prefix + strings.ReplaceAll(uuid.NewString(), "-", ""),
			IsKiosk:   true,
			TableId:   tableId,
			Branches:  []string{branchId},
			ProjectId: projectId,
			Modules: []p.PermissionModule{
				{
					Name:   "Cart",
					Read:   &p.Enabled,
					Create: &p.Enabled,
					Update: &p.Enabled,
					Delete: &p.Enabled,
				},
				{
					Name:   "Transactions",
					Create: &p.Enabled,
				},
			},
		}
		// generate kiosk token for hitting other endpoints
		// replicate normal token payload with allowed permissions
		kioskToken := h.TokenData{
			Issuer:      "ATEON_KIOSK",
			Subject:     "KIOSK_AUTH",
			Audience:    "KIOSK_USERS",
			Duration:    30, // 30 minutes
			Data:        payload,
			PEMFilename: gcc.Conf.FileName + "_private_key",
		}
		signedJWT := kioskToken.GenerateStandardJWT(h.PKCS8)
		if signedJWT == "" {
			ctr.ReturnError(ctx, iris.StatusInternalServerError, nil, h.GetError("KSKTKN422"))
			return
		}

		j := h.JWTData{
			SignedJWT:         signedJWT,
			ContentEncryption: "A256CBC-HS512",
			Algorithm:         "RSA-OAEP-256",
			PEMFilename:       gcc.Conf.FileName + "_public_key",
		}

		token := j.EncryptJWT()

		// initiate order data counters for 2 days
		o.InitiateDailyOrderCounters(token)

		// need to return project details if from qrcode
		response := iris.Map{
			"token":     token,
			"tokenType": "Bearer",
		}
		if tableId != "" {
			response["table"] = t.Table{
				ID:   tableId,
				Name: tableName,
			}
			project, err := prj.FindByIdAndToken(token, projectId)
			if err != nil {
				ctr.ReturnError(ctx, iris.StatusInternalServerError, err, h.GetError("KSKTKN422"))
				return
			}
			response["project"] = prj.Project{
				Name:            project.Name,
				LogoUrl:         project.LogoUrl,
				NameTranslation: project.NameTranslation,
			}
		}

		ctr.SuccessResponse(ctx, response)
	}

}

func ValidateToken(ctx iris.Context) {
	data := u.Payload{}
	jData := h.JWTData{
		PEMFilename:  gcc.Conf.FileName + "_private_key",
		EncryptedJWT: strings.TrimPrefix(ctx.GetHeader("authorization"), "Bearer "), // JWE received
	}
	jData.DecryptJWT(h.PKCS8)
	if jData.SignedJWT != "" { // if tokenized format
		jData.PEMFilename = gcc.Conf.FileName + "_public_key"
		t, e := jData.ValidateStandardJWT()
		if e != nil {
			ctr.ReturnError(ctx, iris.StatusUnauthorized, e, h.GetError("KSKTKN400"))
			return
		}
		err := h.Copy(t.Body, &data)
		if err != nil {
			ctr.ReturnError(ctx, iris.StatusInternalServerError, err, h.GetError("KSKTKN401"))
			return
		}

		// append permissions
		modules := data.Modules
		mappedPermission := map[string]p.PermissionModule{}
		for _, mod := range modules {
			mappedPermission[strings.ToLower(mod.Name)] = mod
		}

		ctx.Values().Set("user", data)
		ctx.Values().Set("permissions", mappedPermission)

		reqQuery := ctx.Request().URL.Query()
		// reqQuery.Add("userId", usr.ID) // causes media-service userId issue
		if data.ProjectId != "" {
			reqQuery.Add("projectId", data.ProjectId)
		}
		ctx.Request().URL.RawQuery = reqQuery.Encode()
	} else {
		ctr.ReturnError(ctx, iris.StatusBadRequest, nil, h.GetError("KSKTKN400"))
		return
	}

	ctx.Next()
}
