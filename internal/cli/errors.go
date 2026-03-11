package cli

import "errors"

var (
	ErrTimeout = errors.New("timeout must be greater than 0")
	ErrNumWork = errors.New("the number of workers must be greater than 0")
	ErrURLReq  = errors.New("repository URL is required")
)
