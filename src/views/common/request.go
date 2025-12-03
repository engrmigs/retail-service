package common

type MultipleIdArray struct {
	Ids []string `json:"_id"`
}

type UpdateManyRequest struct {
	Data   map[string]string `json:"data"`
	Filter map[string]string `json:"filter"`
}
