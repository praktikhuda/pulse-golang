package response

// HTTPError example
type HTTPError struct {
    StatusCode int `json:"statusCode" example:"400"`
    Message    string `json:"message" example:"status bad request"`
}
