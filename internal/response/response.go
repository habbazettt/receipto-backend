package response

import (
	"net/http"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"github.com/habbazettt/receipto-backend/internal/consts"
)

// Envelope is the standard API response structure.
type Envelope struct {
	Code    consts.APIStatus `json:"code"`              // application-level numeric code
	Status  string           `json:"status"`            // short status string, e.g. "OK" or "ERROR"
	Message string           `json:"message,omitempty"` // human-readable message
	Data    interface{}      `json:"data,omitempty"`    // payload for success
	Meta    interface{}      `json:"meta,omitempty"`    // optional metadata (pagination, etc.)
	Errors  interface{}      `json:"errors,omitempty"`  // detailed error payload (optional)
}

// ErrorDetail is optional structured error payload.
type ErrorDetail struct {
	Field   string `json:"field,omitempty"`
	Message string `json:"message,omitempty"`
	Code    string `json:"code,omitempty"`
}

// SendSuccess builds and sends a standard success envelope.
// - c: fiber context
// - data: response payload
// - message: optional human message
// - apiCode: application-level code (use consts.StatusOK usually)
// - meta: optional metadata (pagination etc.)
func SendSuccess(c *fiber.Ctx, data interface{}, message string, apiCode consts.APIStatus, meta interface{}) error {
	if apiCode == 0 {
		apiCode = consts.StatusOK
	}
	env := &Envelope{
		Code:    apiCode,
		Status:  "OK",
		Message: message,
		Data:    data,
		Meta:    meta,
	}
	return c.Status(http.StatusOK).JSON(env)
}

// SendError sends a structured error envelope.
// - c: fiber context
// - apiCode: application-level status code from internal/consts
// - httpStatus: HTTP status code override; if 0, mapping will choose a default
// - message: human-readable message (optional; if empty a default is used)
// - errors: optional structured error details (e.g. field errors)
// - logger: optional zap logger to log server-side errors (pass nil to disable)
func SendError(c *fiber.Ctx, apiCode consts.APIStatus, httpStatus int, message string, errors interface{}, logger *zap.Logger) error {
	// pick default HTTP status if caller doesn't provide explicit one
	if httpStatus == 0 {
		httpStatus = mapAPIStatusToHTTP(apiCode)
	}

	// default message if empty
	if message == "" {
		message = defaultMessageForCode(apiCode)
	}

	// prepare envelope
	env := &Envelope{
		Code:    apiCode,
		Status:  "ERROR",
		Message: message,
		Errors:  errors,
	}

	// log server errors (5xx) if logger provided
	if logger != nil && httpStatus >= 500 {
		logger.Error("api_error",
			zap.Int("http_status", httpStatus),
			zap.Int("api_code", int(apiCode)),
			zap.String("path", c.OriginalURL()),
			zap.String("method", c.Method()),
			zap.Any("errors", errors),
		)
	} else if logger != nil && httpStatus >= 400 {
		// log warnings for client errors optionally
		logger.Warn("api_client_error",
			zap.Int("http_status", httpStatus),
			zap.Int("api_code", int(apiCode)),
			zap.String("path", c.OriginalURL()),
			zap.String("method", c.Method()),
			zap.Any("errors", errors),
		)
	}

	return c.Status(httpStatus).JSON(env)
}

func mapAPIStatusToHTTP(code consts.APIStatus) int {
	switch {
	case code == consts.StatusOK:
		return http.StatusOK
	case code >= 2000 && code < 3000:
		// general errors (client)
		switch code {
		case consts.StatusTooManyRequests:
			return http.StatusTooManyRequests
		default:
			return http.StatusBadRequest
		}
	case code >= 3000 && code < 4000:
		// auth-related
		switch code {
		case consts.StatusAuthTokenExpired, consts.StatusAuthTokenInvalid:
			return http.StatusUnauthorized
		default:
			return http.StatusUnauthorized
		}
	case code >= 4000 && code < 5000:
		// user-related errors often 4xx
		return http.StatusBadRequest
	case code >= 5000 && code < 7000:
		// receipt/transaction domain errors; many are 4xx if client-supplied
		switch code {
		case consts.StatusReceiptNotFound, consts.StatusTransactionNotFound:
			return http.StatusNotFound
		case consts.StatusReceiptDuplicate:
			return http.StatusConflict
		default:
			return http.StatusBadRequest
		}
	case code >= 7000 && code < 10000:
		// domain specific: map to 4xx generally
		return http.StatusBadRequest
	case code >= 10000:
		// ML or infra errors: treat as server errors
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}

// defaultMessageForCode provides a simple fallback message. Keep messages generic to avoid leaking details.
func defaultMessageForCode(code consts.APIStatus) string {
	switch code {
	case consts.StatusOK:
		return "success"
	case consts.StatusBadRequest:
		return "bad request"
	case consts.StatusUnauthorized:
		return "unauthorized"
	case consts.StatusForbidden:
		return "forbidden"
	case consts.StatusNotFound:
		return "not found"
	case consts.StatusConflict:
		return "conflict"
	case consts.StatusTooManyRequests:
		return "rate limit exceeded"
	case consts.StatusInternalServerError:
		return "internal server error"
	default:
		// fall back to generic
		return "an error occurred"
	}
}
