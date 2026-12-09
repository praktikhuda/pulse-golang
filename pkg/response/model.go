package response

type Response struct {
	Status  string `json:"status" example:"success"`
	Message string `json:"message" example:"Operation successful"`
	Data    any    `json:"data,omitempty"`
}

type PaginatedResponse struct {
	Status   string   `json:"status" example:"success"`
	Message  string   `json:"message" example:"Operation successful"`
	Data     any      `json:"data"`
	Metadata Metadata `json:"metadata"`
}

type ErrorResponse struct {
	Status  string `json:"status" example:"error"`
	Message string `json:"message" example:"An error occurred"`
	Error   string `json:"error,omitempty"`
}

type Metadata struct {
	Total    int64  `json:"total" example:"100"`
	Page     int    `json:"page" example:"1"`
	Limit    int    `json:"limit" example:"10"`
	OrderBy  string `json:"order_by,omitempty" example:"name"`
	OrderDir string `json:"order_dir,omitempty" example:"asc"`
}
