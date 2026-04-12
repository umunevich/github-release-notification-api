package apperror

type AppError struct {
	Code    string
	Message string
	Err     error
}

const (
	CodeBadRequest   = "bad_request"
	CodeNotFound     = "not_found"
	CodeConflict     = "conflict"
	CodeInternal     = "internal"
	CodeUnauthorized = "unauthorized"
)

func (e *AppError) Error() string {
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func BadRequest(msg string) error {
	return &AppError{
		Code:    CodeBadRequest,
		Message: msg,
	}
}

func NotFound(msg string) error {
	return &AppError{
		Code:    CodeNotFound,
		Message: msg,
	}
}

func Conflict(msg string) error {
	return &AppError{
		Code:    CodeConflict,
		Message: msg,
	}
}

func Unauthorized(msg string) error {
	return &AppError{
		Code:    CodeUnauthorized,
		Message: msg,
	}
}

func Internal(err error, msg string) error {
	return &AppError{
		Code:    CodeInternal,
		Message: msg,
		Err:     err,
	}
}
