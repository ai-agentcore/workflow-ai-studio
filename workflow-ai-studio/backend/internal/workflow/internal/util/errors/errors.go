package errors

import "fmt"

type ErrorCode struct {
	Code           string
	HttpStatusCode int
}
type AppError struct {
	ErrCode ErrorCode
	Message string
	Err     error
}

func (e *AppError) Error() string            { return fmt.Sprintf("%s: %s", e.ErrCode.Code, e.Message) }
func (e *AppError) Unwrap() error            { return e.Err }
func (e *AppError) Wrap(err error) *AppError { e.Err = err; return e }
func (e ErrorCode) ToAppError(message string) *AppError {
	return &AppError{ErrCode: e, Message: message}
}
func NewErrorCode(code string, status int) ErrorCode { return ErrorCode{code, status} }

var (
	ErrorCodeInvalidDSLFormat   = NewErrorCode("ERR_INVALID_DSL_FORMAT", 400)
	ErrorCodeInvalidDSLEncoding = NewErrorCode("ERR_INVALID_DSL_ENCODING", 400)
	ErrorCodeDSLConversionError = NewErrorCode("ERR_DSL_CONVERSION_ERROR", 400)
)

func NewBadRequestError(m string) *AppError {
	return NewErrorCode("ERR_BAD_REQUEST", 400).ToAppError(m)
}
func NewValidationError(m string) *AppError {
	return NewErrorCode("ERR_VALIDATION_FAILED", 400).ToAppError(m)
}
func NewUnauthorizedError(m string) *AppError {
	return NewErrorCode("ERR_UNAUTHORIZED", 401).ToAppError(m)
}
func NewForbiddenError(m string) *AppError { return NewErrorCode("ERR_FORBIDDEN", 403).ToAppError(m) }
func NewNotFoundError(m string) *AppError  { return NewErrorCode("ERR_NOT_FOUND", 404).ToAppError(m) }
func NewConflictError(m string) *AppError  { return NewErrorCode("ERR_CONFLICT", 409).ToAppError(m) }
func NewQuotaExceededError(m string) *AppError {
	return NewErrorCode("ERR_QUOTA_EXCEEDED", 429).ToAppError(m)
}
func NewInternalServerError(m string) *AppError {
	return NewErrorCode("ERR_INTERNAL_SERVER_ERROR", 500).ToAppError(m)
}
func NewServiceUnavailableError(m string) *AppError {
	return NewErrorCode("ERR_SERVICE_UNAVAILABLE", 503).ToAppError(m)
}

var ErrorCodeServiceUnavailable = NewErrorCode("ERR_SERVICE_UNAVAILABLE", 503)
var ErrorCodeValidationFailed = NewErrorCode("ERR_VALIDATION_FAILED", 400)
var ErrorCodeBadRequest = NewErrorCode("ERR_BAD_REQUEST", 400)
