package httpapi

import "net/http"

// APIError is the {code,msg} body api.php has always returned. HTTP status is
// derived the same way json_error() does it: 4xx/5xx codes pass through,
// anything else (including the default code 1) becomes 400.
type APIError struct {
	Code int
	Msg  string
}

func (e *APIError) Error() string { return e.Msg }

// NewError builds an error with an explicit business code.
func NewError(code int, msg string) *APIError { return &APIError{Code: code, Msg: msg} }

// BadRequest is the common "参数错误" case: HTTP 400, code 1.
func BadRequest(msg string) *APIError { return &APIError{Code: 1, Msg: msg} }

func statusForCode(code int) int {
	if code >= 400 && code <= 599 {
		return code
	}
	return http.StatusBadRequest
}
