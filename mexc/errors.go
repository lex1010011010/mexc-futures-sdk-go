package mexc

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type MexcError interface {
	error
	GetUserFriendlyMessage() string
	GetDetails() map[string]any
}

type MexcFuturesError struct {
	Message       string
	Code          any
	StatusCode    *int
	OriginalError any
	Timestamp     time.Time
}

func NewMexcFuturesError(message string, code any, statusCode *int, original any) *MexcFuturesError {
	return &MexcFuturesError{
		Message:       message,
		Code:          code,
		StatusCode:    statusCode,
		OriginalError: original,
		Timestamp:     time.Now(),
	}
}

func (e *MexcFuturesError) Error() string {
	return e.Message
}

func (e *MexcFuturesError) GetUserFriendlyMessage() string {
	return e.Message
}

func (e *MexcFuturesError) GetDetails() map[string]any {
	var sc any
	if e.StatusCode != nil {
		sc = *e.StatusCode
	}
	return map[string]any{
		"name":       "MexcFuturesError",
		"message":    e.Message,
		"code":       e.Code,
		"statusCode": sc,
		"timestamp":  e.Timestamp.UTC().Format(time.RFC3339),
	}
}

type MexcAuthenticationError struct {
	*MexcFuturesError
}

func NewMexcAuthenticationError(message string, original any) *MexcAuthenticationError {
	def := "Authentication failed. Please check your authorization token."
	sc := 401
	if message == "" {
		message = def
	}
	return &MexcAuthenticationError{
		MexcFuturesError: NewMexcFuturesError(message, "AUTH_ERROR", &sc, original),
	}
}

func (e *MexcAuthenticationError) GetUserFriendlyMessage() string {
	if e.StatusCode != nil && *e.StatusCode == 401 {
		return "Authentication failed. Your authorization token may be expired or invalid. Please update your WEB token from browser Developer Tools."
	}
	return fmt.Sprintf("Authentication error: %s", e.Message)
}

type MexcApiError struct {
	*MexcFuturesError
	Endpoint     string
	Method       string
	ResponseData any
}

func NewMexcApiError(message string, code any, status int, endpoint, method string, responseData any, original any) *MexcApiError {
	return &MexcApiError{
		MexcFuturesError: NewMexcFuturesError(message, code, &status, original),
		Endpoint:         endpoint,
		Method:           method,
		ResponseData:     responseData,
	}
}

func (e *MexcApiError) GetUserFriendlyMessage() string {
	if e.StatusCode == nil {
		return fmt.Sprintf("API Error: %s", e.Message)
	}
	switch *e.StatusCode {
	case 400:
		return fmt.Sprintf("Bad Request: %s. Please check your request parameters.", e.Message)
	case 401:
		return fmt.Sprintf("Unauthorized: %s. Your authorization token may be expired.", e.Message)
	case 403:
		return fmt.Sprintf("Forbidden: %s. You don't have permission for this operation.", e.Message)
	case 404:
		return fmt.Sprintf("Not Found: %s. The requested resource was not found.", e.Message)
	case 429:
		return fmt.Sprintf("Rate Limit Exceeded: %s. Please reduce request frequency.", e.Message)
	case 500:
		return fmt.Sprintf("Server Error: %s. MEXC server is experiencing issues.", e.Message)
	case 502, 503, 504:
		return fmt.Sprintf("Service Unavailable: %s. MEXC service is temporarily unavailable.", e.Message)
	default:
		return fmt.Sprintf("API Error (%d): %s", *e.StatusCode, e.Message)
	}
}

func (e *MexcApiError) GetDetails() map[string]any {
	d := e.MexcFuturesError.GetDetails()
	d["endpoint"] = e.Endpoint
	d["method"] = e.Method
	d["responseData"] = e.ResponseData
	return d
}

type MexcNetworkError struct {
	*MexcFuturesError
}

func NewMexcNetworkError(message string, original any) *MexcNetworkError {
	return &MexcNetworkError{
		MexcFuturesError: NewMexcFuturesError(message, "NETWORK_ERROR", nil, original),
	}
}

func (e *MexcNetworkError) GetUserFriendlyMessage() string {
	m := strings.ToLower(e.Message)
	if strings.Contains(m, "timeout") {
		return "Request timeout. Please check your internet connection and try again."
	}
	if strings.Contains(m, "enotfound") || strings.Contains(m, "econnrefused") {
		return "Connection failed. Please check your internet connection."
	}
	return fmt.Sprintf("Network error: %s", e.Message)
}

type MexcValidationError struct {
	*MexcFuturesError
	Field *string
}

func NewMexcValidationError(message string, field *string) *MexcValidationError {
	err := NewMexcFuturesError(message, "VALIDATION_ERROR", nil, nil)
	return &MexcValidationError{MexcFuturesError: err, Field: field}
}

func (e *MexcValidationError) GetUserFriendlyMessage() string {
	if e.Field != nil {
		return fmt.Sprintf("Validation error for field '%s': %s", *e.Field, e.Message)
	}
	return fmt.Sprintf("Validation error: %s", e.Message)
}

type MexcSignatureError struct {
	*MexcFuturesError
}

func NewMexcSignatureError(message string, original any) *MexcSignatureError {
	if message == "" {
		message = "Request signature verification failed"
	}
	code := 602
	return &MexcSignatureError{
		MexcFuturesError: NewMexcFuturesError(message, "SIGNATURE_ERROR", &code, original),
	}
}

func (e *MexcSignatureError) GetUserFriendlyMessage() string {
	return "Signature verification failed. This usually means your authorization token is invalid or expired. Please get a fresh WEB token from your browser."
}

type MexcRateLimitError struct {
	*MexcFuturesError
	RetryAfter *int
}

func NewMexcRateLimitError(message string, retryAfter *int, original any) *MexcRateLimitError {
	sc := 429
	return &MexcRateLimitError{
		MexcFuturesError: NewMexcFuturesError(message, "RATE_LIMIT", &sc, original),
		RetryAfter:       retryAfter,
	}
}

func (e *MexcRateLimitError) GetUserFriendlyMessage() string {
	if e.RetryAfter != nil {
		return fmt.Sprintf("Rate limit exceeded: %s. Please retry after %d seconds.", e.Message, *e.RetryAfter)
	}
	return fmt.Sprintf("Rate limit exceeded: %s.", e.Message)
}

type AxiosResponse struct {
	Status  int
	Data    map[string]any
	Headers map[string]string
}

type AxiosError struct {
	Code     string
	Message  string
	Response *AxiosResponse
}

func ParseAxiosError(ax AxiosError, endpoint, method string) MexcError {
	lcCode := strings.ToUpper(ax.Code)

	if lcCode == "ENOTFOUND" || lcCode == "ECONNREFUSED" {
		return NewMexcNetworkError(ax.Message, ax)
	}
	if lcCode == "ECONNABORTED" || strings.Contains(strings.ToLower(ax.Message), "timeout") {
		return NewMexcNetworkError("Request timeout", ax)
	}

	if ax.Response != nil {
		status := ax.Response.Status
		data := ax.Response.Data
		message := ax.Message
		if v, ok := data["message"].(string); ok && v != "" {
			message = v
		}
		code := any(status)
		if c, ok := data["code"]; ok {
			code = c
		}

		switch status {
		case 401:
			return NewMexcAuthenticationError(message, ax)
		case 429:
			var retryAfter *int
			if ax.Response.Headers != nil {
				if v, ok := ax.Response.Headers["retry-after"]; ok {
					if n, err := parseInt(v); err == nil {
						retryAfter = &n
					}
				}
			}
			return NewMexcRateLimitError(message, retryAfter, ax)
		default:
			msgLower := strings.ToLower(message)
			if code == 602 || strings.Contains(msgLower, "signature") {
				return NewMexcSignatureError(message, ax)
			}
			return NewMexcApiError(message, code, status, endpoint, method, data, ax)
		}
	}

	return NewMexcFuturesError(
		firstNonEmpty(ax.Message, "Unknown error"),
		"UNKNOWN_ERROR",
		nil,
		ax,
	)
}

func FormatErrorForLogging(err MexcError) string {
	d := err.GetDetails()
	b, _ := json.MarshalIndent(d, "", "  ")
	return fmt.Sprintf("%s\nDetails: %s", err.GetUserFriendlyMessage(), string(b))
}

func parseInt(s string) (int, error) {
	var n int
	if _, err := fmt.Sscanf(strings.TrimSpace(s), "%d", &n); err != nil {
		return 0, err
	}
	return n, nil
}

func firstNonEmpty(s, fallback string) string {
	if strings.TrimSpace(s) != "" {
		return s
	}
	return fallback
}
