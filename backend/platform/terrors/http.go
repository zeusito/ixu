package terrors

import "net/http"

// HTTPStatus returns the HTTP status code for this error's code.
func (t Terror) HTTPStatus() int {
	return HTTPStatusForCode(t.code)
}

// HTTPCode returns the normalized error code suitable for an HTTP response.
// Unknown or empty codes are reported as INTERNAL_ERROR.
func (t Terror) HTTPCode() ErrCode {
	if !isKnownCode(t.code) {
		return ErrCodeInternalError
	}
	return t.code
}

// HTTPMessage returns the message safe to expose in an HTTP response.
// Unknown codes always return a generic internal error message.
func (t Terror) HTTPMessage() string {
	if !isKnownCode(t.code) {
		return defaultHTTPMessage(ErrCodeInternalError)
	}
	switch t.code {
	case ErrCodeOperationFailed, ErrCodeInternalError:
		return defaultHTTPMessage(t.code)
	}
	if t.msg != "" {
		return t.msg
	}
	return defaultHTTPMessage(t.code)
}

// HTTPStatus returns the HTTP status code for err, defaulting to 500 for
// non-terrors errors.
func HTTPStatus(err error) int {
	if t, ok := AsTerror(err); ok {
		return t.HTTPStatus()
	}
	return http.StatusInternalServerError
}

// HTTPStatusForCode maps an ErrCode to its HTTP status code.
func HTTPStatusForCode(code ErrCode) int {
	switch code {
	case ErrCodeRecordNotFound:
		return http.StatusNotFound
	case ErrCodePreconditionFailed, ErrCodeInvalidJSON:
		return http.StatusBadRequest
	case ErrCodeUnsupportedMediaType:
		return http.StatusUnsupportedMediaType
	case ErrCodePayloadTooLarge:
		return http.StatusRequestEntityTooLarge
	case ErrCodeRateLimitExceeded:
		return http.StatusTooManyRequests
	case ErrCodeUnauthorized:
		return http.StatusUnauthorized
	case ErrCodeForbidden, ErrCodeCORSOriginNotAllowed, ErrCodeCORSMethodNotAllowed, ErrCodeCORSHeaderNotAllowed:
		return http.StatusForbidden
	case ErrCodeDuplicateRecord:
		return http.StatusConflict
	case ErrCodeValidationFailed:
		return http.StatusUnprocessableEntity
	case ErrCodeRequestTimeout:
		return http.StatusGatewayTimeout
	case ErrCodeOperationFailed, ErrCodeInternalError:
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}

func isKnownCode(code ErrCode) bool {
	switch code {
	case ErrCodeRecordNotFound,
		ErrCodePreconditionFailed,
		ErrCodeRateLimitExceeded,
		ErrCodeUnauthorized,
		ErrCodeForbidden,
		ErrCodeOperationFailed,
		ErrCodeDuplicateRecord,
		ErrCodeInternalError,
		ErrCodeInvalidJSON,
		ErrCodeUnsupportedMediaType,
		ErrCodePayloadTooLarge,
		ErrCodeValidationFailed,
		ErrCodeRequestTimeout,
		ErrCodeCORSOriginNotAllowed,
		ErrCodeCORSMethodNotAllowed,
		ErrCodeCORSHeaderNotAllowed:
		return true
	default:
		return false
	}
}

func defaultHTTPMessage(code ErrCode) string {
	switch code {
	case ErrCodeRecordNotFound:
		return "resource not found"
	case ErrCodePreconditionFailed:
		return "precondition failed"
	case ErrCodeRateLimitExceeded:
		return "rate limit exceeded"
	case ErrCodeUnauthorized:
		return "unauthorized"
	case ErrCodeForbidden:
		return "forbidden"
	case ErrCodeOperationFailed:
		return "operation failed"
	case ErrCodeDuplicateRecord:
		return "duplicate record"
	case ErrCodeInvalidJSON:
		return "request body must contain a single valid JSON value"
	case ErrCodeUnsupportedMediaType:
		return "Content-Type must be application/json"
	case ErrCodePayloadTooLarge:
		return "request body is too large"
	case ErrCodeValidationFailed:
		return "request validation failed"
	case ErrCodeRequestTimeout:
		return "request timed out"
	case ErrCodeCORSOriginNotAllowed:
		return "origin is not allowed"
	case ErrCodeCORSMethodNotAllowed:
		return "requested method is not allowed"
	case ErrCodeCORSHeaderNotAllowed:
		return "requested header is not allowed"
	case ErrCodeInternalError:
		return "internal server error"
	default:
		return "internal server error"
	}
}
