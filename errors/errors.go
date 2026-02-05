package errors

import "fmt"

// KiotVietAPIError is the base error type for all KiotViet API errors
type KiotVietAPIError struct {
	StatusCode   int
	ErrorCode    string
	ErrorMessage string
	ResponseBody interface{}
}

func (e *KiotVietAPIError) Error() string {
	if e.ErrorCode != "" {
		return fmt.Sprintf("KiotViet API Error [%d] %s: %s", e.StatusCode, e.ErrorCode, e.ErrorMessage)
	}
	return fmt.Sprintf("KiotViet API Error [%d]: %s", e.StatusCode, e.ErrorMessage)
}

// NewKiotVietAPIError creates a new KiotVietAPIError
func NewKiotVietAPIError(statusCode int, errorCode, message string, responseBody interface{}) *KiotVietAPIError {
	return &KiotVietAPIError{
		StatusCode:   statusCode,
		ErrorCode:    errorCode,
		ErrorMessage: message,
		ResponseBody: responseBody,
	}
}

// AuthenticationError represents a 401 authentication failure
type AuthenticationError struct {
	*KiotVietAPIError
}

func NewAuthenticationError(message string, responseBody interface{}) *AuthenticationError {
	return &AuthenticationError{
		KiotVietAPIError: &KiotVietAPIError{
			StatusCode:   401,
			ErrorMessage: fmt.Sprintf("Authentication Failed: %s", message),
			ResponseBody: responseBody,
		},
	}
}

// NotFoundError represents a 404 resource not found error
type NotFoundError struct {
	*KiotVietAPIError
}

func NewNotFoundError(message string, responseBody interface{}) *NotFoundError {
	return &NotFoundError{
		KiotVietAPIError: &KiotVietAPIError{
			StatusCode:   404,
			ErrorMessage: fmt.Sprintf("Resource Not Found: %s", message),
			ResponseBody: responseBody,
		},
	}
}

// RateLimitError represents a 429 rate limit exceeded error
type RateLimitError struct {
	*KiotVietAPIError
}

func NewRateLimitError(message string, responseBody interface{}) *RateLimitError {
	return &RateLimitError{
		KiotVietAPIError: &KiotVietAPIError{
			StatusCode:   429,
			ErrorMessage: fmt.Sprintf("Rate Limit Exceeded: %s", message),
			ResponseBody: responseBody,
		},
	}
}

// ForbiddenError represents a 403 access forbidden error
type ForbiddenError struct {
	*KiotVietAPIError
}

func NewForbiddenError(message string, responseBody interface{}) *ForbiddenError {
	return &ForbiddenError{
		KiotVietAPIError: &KiotVietAPIError{
			StatusCode:   403,
			ErrorMessage: fmt.Sprintf("Access Forbidden: %s", message),
			ResponseBody: responseBody,
		},
	}
}

// ValidationError represents a 400 validation error
type ValidationError struct {
	*KiotVietAPIError
}

func NewValidationError(message string, errorCode string, responseBody interface{}) *ValidationError {
	return &ValidationError{
		KiotVietAPIError: &KiotVietAPIError{
			StatusCode:   400,
			ErrorCode:    errorCode,
			ErrorMessage: message,
			ResponseBody: responseBody,
		},
	}
}
