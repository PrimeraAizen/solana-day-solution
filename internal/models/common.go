package models

// APIResponse represents a standard API response structure
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *APIError   `json:"error,omitempty"`
}

// APIError represents error details in API responses
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// NewSuccessResponse creates a new success response
func NewSuccessResponse(data interface{}) *APIResponse {
	return &APIResponse{
		Success: true,
		Data:    data,
	}
}

// NewErrorResponse creates a new error response
func NewErrorResponse(code, message, details string) *APIResponse {
	return &APIResponse{
		Success: false,
		Error: &APIError{
			Code:    code,
			Message: message,
			Details: details,
		},
	}
}

// HTTPError represents HTTP error with status code
type HTTPError struct {
	StatusCode int    `json:"statusCode"`
	Message    string `json:"message"`
	Details    string `json:"details,omitempty"`
}

// Error implements the error interface
func (e *HTTPError) Error() string {
	return e.Message
}

// NewHTTPError creates a new HTTP error
func NewHTTPError(statusCode int, message, details string) *HTTPError {
	return &HTTPError{
		StatusCode: statusCode,
		Message:    message,
		Details:    details,
	}
}

// Common error codes and messages
const (
	ErrCodeBadRequest       = "BAD_REQUEST"
	ErrCodeInternalServer   = "INTERNAL_SERVER_ERROR"
	ErrCodeNotFound         = "NOT_FOUND"
	ErrCodeUnauthorized     = "UNAUTHORIZED"
	ErrCodeValidation       = "VALIDATION_ERROR"
	ErrCodeJupiterAPI       = "JUPITER_API_ERROR"
	ErrCodeJitoAPI          = "JITO_API_ERROR"
	ErrCodeTransactionError = "TRANSACTION_ERROR"
	ErrCodeBundleError      = "BUNDLE_ERROR"
)

// Common error messages
const (
	MsgBadRequest       = "Bad request"
	MsgInternalServer   = "Internal server error"
	MsgNotFound         = "Resource not found"
	MsgUnauthorized     = "Unauthorized"
	MsgValidation       = "Validation error"
	MsgJupiterAPI       = "Jupiter API error"
	MsgJitoAPI          = "Jito API error"
	MsgTransactionError = "Transaction error"
	MsgBundleError      = "Bundle submission error"
)

// Health represents the health status of the service
type Health struct {
	Status    string            `json:"status"`
	Timestamp string            `json:"timestamp"`
	Services  map[string]string `json:"services"`
}
