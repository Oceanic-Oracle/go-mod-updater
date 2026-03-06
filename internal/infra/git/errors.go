package git

import "errors"

var (
	ErrCreateTempDir = errors.New("failed to create temp directory")
	ErrCloneFailed   = errors.New("git clone failed")
	ErrAbsPathFailed = errors.New("failed to resolve absolute path")
)
