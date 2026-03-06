package service

import "errors"

var (
	ErrNoGoModFound    = errors.New("no go.mod found in repository")
	ErrCloneFailed     = errors.New("failed to clone repository")
	ErrReadFailed      = errors.New("failed to read file")
	ErrParseFailed     = errors.New("failed to parse go.mod")
	ErrCheckDepsFailed = errors.New("failed to check dependencies")
)
