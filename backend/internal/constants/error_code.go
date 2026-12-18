package constants

var (
	CodeValidationError    string  = "VALIDATION_ERROR"
	CodeMalformedJSON      string  = "MALFORMED_JSON"
	CodeUnauthenticated    string  = "UNAUTHENTICATED"
	CodeForbidden          string  = "FORBIDDEN"
	CodeCSRFInvalid        string  = "CSRF_INVALID"
	CodeNotFound           *string = new("ROUTE_NOT_FOUND")
	CodeNoMethodFound      *string = new("NO_METHOD_FOUND")
	CodeInternalError      *string = new("INTERNAL_ERROR")
	CodeServiceUnavailable string  = "SERVICE_UNAVAILABLE"

	CodeInvalidCredentials string = "INVALID_CREDENTIALS"
	CodeEmailTaken         string = "EMAIL_TAKEN"
	CodeProductNotFound    string = "PRODUCT_NOT_FOUND"
	CodeCartNotFound       string = "CART_NOT_FOUND"
	CodeOrderNotFound      string = "ORDER_NOT_FOUND"
)
