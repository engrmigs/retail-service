package common

type SortPagination struct {
	SortBy     string `json:"sortBy" url:"sortBy"`
	SortOrder  string `json:"sortOrder" url:"sortOrder"`
	Page       int    `json:"page" url:"page"`
	Limit      int    `json:"limit" url:"limit"`
	Total      int    `json:"total" url:"-"`
	Count      int    `json:"count" url:"-"`
	TotalPages int    `json:"totalPages" url:"-"`
}

type RawDataRequest struct {
	Data       map[string]string `json:"data"`
	Meta       SortPagination    `json:"meta,omitempty"`
	Projection map[string]int    `json:"projection,omitempty"`
}

type MultipleIdRequest struct {
	ID         []string       `json:"_id"`
	Meta       SortPagination `json:"meta,omitempty"`
	Projection map[string]int `json:"projection,omitempty"`
}
