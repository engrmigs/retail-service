package base

import (
	b "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/base"
	c "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/views/common"
)

type SingleBaseRequest struct {
	// place request body contents here
}

type FilterBaseRequest struct {
	ID string `json:"_id,omitempty" url:"branchId"`
}

type BaseView struct {
	Data    b.Base `json:"data"`
	Message string `json:"message"`
}

type BaseListView struct {
	Data    []b.Base         `json:"data"`
	Message string           `json:"message"`
	Meta    c.SortPagination `json:"meta"`
}
