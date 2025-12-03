package loyalty_program

import (
	"errors"

	"github.com/kataras/iris/v12"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"

	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
)

type RedeemProgramRequest struct {
	ProjectId       string  `json:"projectId" validate:"required"`
	UserId          string  `json:"userId" validate:"required"`
	OrderId         string  `json:"orderId,omitempty"`
	RawAmount       float64 `json:"rawAmount,omitempty"`
	BranchIds       string  `json:"branchId,omitempty"`
	CustomerGroupId string  `json:"customerGroupId,omitempty"`
}

type UserDetails struct {
	ID               string   `json:"_id,omitempty"`
	CustomerGroupIds []string `json:"customerGroupIds,omitempty"`
}

type ApplicableProgramsRequest struct {
	ProjectId   string            `json:"projectId" validate:"required"`
	OrderId     string            `json:"orderId,omitempty"`
	UserDetails *UserDetails      `json:"userDetails,omitempty"`
	IsAutomatic *bool             `json:"isAutomatic,omitempty"`
	Pagination  *h.SortPagination `json:"pagination,omitempty"`
}

func GetApplicablePrograms(projectId string) (program []LoyaltyProgram, err error) {
	automatic := true
	req := ApplicableProgramsRequest{
		ProjectId: projectId,
		// OrderId:   orderId,
		// UserDetails: &UserDetails{
		// 	ID:               user.ID,
		// 	CustomerGroupIds: user.CustomerGroupIds,
		// },
		IsAutomatic: &automatic,
	}
	reqBody := h.StructToMap(req, "json", false)
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/get-applicable-programs",
		Method: "POST",
		Body:   reqBody,
	}
	res, err := request.Consume()
	if err != nil {
		return
	}
	if res.StatusCode != iris.StatusOK {
		err = errors.New(res.Message)
		return
	}

	autoRewards, err := UnmarshalMany(res)
	if len(autoRewards) == 0 {
		err = errors.New("no eligible rewards for was found")
	} else {
		program = autoRewards
	}
	return

}

func RedeemReward(ctx iris.Context, programId string, req RedeemProgramRequest) (statusCode int, err error) {
	statusCode = 400
	reqBody := h.StructToMap(req, "json", false)
	request := s.Request{
		Uri:    cfg.Services[module] + "/api/v1/" + module + "/" + programId + "/redeem",
		Method: "POST",
		Body:   reqBody,
	}
	res, err := request.Consume()
	if err != nil {
		return
	}
	statusCode = res.StatusCode
	if res.StatusCode != iris.StatusOK {
		err = errors.New(res.Message)
		return
	}
	return
}
