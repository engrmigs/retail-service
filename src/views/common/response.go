package common

type ErrorResponse struct {
	Message string   `json:"message"`
	Errors  []string `json:"errors"`
}

type SuccessResponse struct {
	Message string `json:"message" example:"success"`
}

type MultipleCreateIdResponse struct {
	Data    MultipleIdArray `json:"data"`
	Message string          `json:"message" example:"success"`
}

type UpdateResults struct {
	ModifiedCount int64 `json:"modifiedCount"`
}

type UpdateManyResponse struct {
	Data    UpdateResults `json:"data"`
	Message string        `json:"message" example:"success"`
}
