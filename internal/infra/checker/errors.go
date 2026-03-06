package checker

import "errors"

var (
	ErrModuleNotFound   = errors.New("module not found on proxy")
	ErrAccessDenied     = errors.New("access denied to module")
	ErrRateLimited      = errors.New("rate limited by proxy")
	ErrUnexpectedStatus = errors.New("proxy returned unexpected status")
	ErrEmptyVersion     = errors.New("empty version in response")
	ErrCreateRequest    = errors.New("failed to create request")
	ErrRequestProxy     = errors.New("failed to request proxy")
	ErrReadResponse     = errors.New("failed to read response")
	ErrParseJSON        = errors.New("failed to parse JSON response")
)
