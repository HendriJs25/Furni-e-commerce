package error

type ValidationResponse struct {
	Field   string `json:"field,omitempty"`
	Code    int    `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}
