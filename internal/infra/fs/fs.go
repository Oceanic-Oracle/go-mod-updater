package fs

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
)

type IFS interface {
	FindGoModFiles(ctx context.Context, rootPath string) []string
	ReadFile(ctx context.Context, path string) ([]byte, error)
	Remove(ctx context.Context, rootPath string) error
}

type FS struct {
	logger *slog.Logger
}

//nolint:iface // mocking
func NewFS(logger *slog.Logger) IFS {
	return &FS{logger: logger}
}

func (f *FS) FindGoModFiles(ctx context.Context, rootPath string) []string {
	var files []string

	_ = filepath.WalkDir(rootPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			f.logger.DebugContext(ctx, "skip path during walk", "path", path, "error", err)
			return nil
		}

		if !d.IsDir() && d.Name() == "go.mod" {
			files = append(files, path)
		}

		return nil
	})

	f.logger.DebugContext(ctx, "found go.mod files", "count", len(files))
	return files
}

func (f *FS) ReadFile(ctx context.Context, path string) ([]byte, error) {
	//nolint:gosec // not user input
	content, err := os.ReadFile(path)
	if err != nil {
		f.logger.DebugContext(ctx, "failed to read file", "path", path, "error", err)
		return nil, fmt.Errorf("%w: %s: %w", ErrReadFileFailed, path, err)
	}
	return content, nil
}

func (f *FS) Remove(ctx context.Context, rootPath string) error {
	if rootPath == "" {
		return ErrEmptyRootPath
	}

	if err := os.RemoveAll(rootPath); err != nil {
		f.logger.WarnContext(ctx, "failed to remove path", "path", rootPath, "error", err)
		return fmt.Errorf("%w: %s: %w", ErrRemoveFailed, rootPath, err)
	}

	f.logger.DebugContext(ctx, "path removed", "path", rootPath)
	return nil
}
