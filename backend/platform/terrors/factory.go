package terrors

const (
	ErrCodeRecordNotFound     ErrCode = "RECORD_NOT_FOUND"
	ErrCodePreconditionFailed ErrCode = "PRECONDITION_FAILED"
	ErrCodeRateLimitExceeded  ErrCode = "RATE_LIMIT_EXCEEDED"
	ErrCodeUnauthorized       ErrCode = "UNAUTHORIZED"
	ErrCodeForbidden          ErrCode = "FORBIDDEN"
	ErrCodeOperationFailed    ErrCode = "OPERATION_FAILED"
	ErrCodeDuplicateRecord    ErrCode = "DUPLICATE_RECORD"
	ErrCodeInternalError      ErrCode = "INTERNAL_ERROR"

	ErrCodeInvalidJSON          ErrCode = "INVALID_JSON"
	ErrCodeUnsupportedMediaType ErrCode = "UNSUPPORTED_MEDIA_TYPE"
	ErrCodePayloadTooLarge      ErrCode = "PAYLOAD_TOO_LARGE"
	ErrCodeValidationFailed     ErrCode = "VALIDATION_FAILED"
	ErrCodeRequestTimeout       ErrCode = "REQUEST_TIMEOUT"
	ErrCodeCORSOriginNotAllowed ErrCode = "CORS_ORIGIN_NOT_ALLOWED"
	ErrCodeCORSMethodNotAllowed ErrCode = "CORS_METHOD_NOT_ALLOWED"
	ErrCodeCORSHeaderNotAllowed ErrCode = "CORS_HEADER_NOT_ALLOWED"
)

// New returns an empty Builder.
func New() *Builder {
	return &Builder{}
}

func ErrRecordNotFound() *Builder {
	return New().Code(ErrCodeRecordNotFound)
}

func ErrPreconditionFailed() *Builder {
	return New().Code(ErrCodePreconditionFailed)
}

func ErrRateLimitExceeded() *Builder {
	return New().Code(ErrCodeRateLimitExceeded)
}

func ErrUnauthorized() *Builder {
	return New().Code(ErrCodeUnauthorized)
}

func ErrForbidden() *Builder {
	return New().Code(ErrCodeForbidden)
}

func ErrOperationFailed() *Builder {
	return New().Code(ErrCodeOperationFailed)
}

func ErrDuplicateRecord() *Builder {
	return New().Code(ErrCodeDuplicateRecord)
}

func ErrInternalError() *Builder {
	return New().Code(ErrCodeInternalError)
}

func ErrInvalidJSON() *Builder {
	return New().Code(ErrCodeInvalidJSON)
}

func ErrUnsupportedMediaType() *Builder {
	return New().Code(ErrCodeUnsupportedMediaType)
}

func ErrPayloadTooLarge() *Builder {
	return New().Code(ErrCodePayloadTooLarge)
}

func ErrValidationFailed() *Builder {
	return New().Code(ErrCodeValidationFailed)
}

func ErrRequestTimeout() *Builder {
	return New().Code(ErrCodeRequestTimeout)
}

func ErrCORSOriginNotAllowed() *Builder {
	return New().Code(ErrCodeCORSOriginNotAllowed)
}

func ErrCORSMethodNotAllowed() *Builder {
	return New().Code(ErrCodeCORSMethodNotAllowed)
}

func ErrCORSHeaderNotAllowed() *Builder {
	return New().Code(ErrCodeCORSHeaderNotAllowed)
}
