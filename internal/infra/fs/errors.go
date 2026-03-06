package fs

import "errors"

var (
	ErrReadFileFailed = errors.New("failed to read file")
	ErrRemoveFailed   = errors.New("failed to remove path")
	ErrWalkFailed     = errors.New("failed to walk directory")
	ErrEmptyRootPath  = errors.New("root path cannot be empty")
)
