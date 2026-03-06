package git

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
)

type IGit interface {
	Clone(ctx context.Context, url string) (string, error)
}

type Git struct {
	logger *slog.Logger
}

//nolint:iface // mocking
func NewGit(logger *slog.Logger) IGit {
	return &Git{logger: logger}
}

func (g *Git) Clone(ctx context.Context, url string) (string, error) {
	dir, err := os.MkdirTemp("", "repo-*")
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrCreateTempDir, err)
	}

	g.logger.DebugContext(ctx, "cloning repository", "url", url, "temp_dir", dir)

	//nolint:gosec // validated by caller
	cmd := exec.CommandContext(ctx, "git", "clone", "--depth", "1", "--quiet", url, dir)
	cmd.Stdout = nil
	cmd.Stderr = nil

	if err := cmd.Run(); err != nil {
		func() { _ = os.RemoveAll(dir) }()
		g.logger.DebugContext(ctx, "clone failed, cleaned up temp dir", "url", url, "error", err)
		return "", fmt.Errorf("%w: %s: %w", ErrCloneFailed, url, err)
	}

	absPath, err := filepath.Abs(dir)
	if err != nil {
		g.logger.WarnContext(ctx, "failed to resolve absolute path", "path", dir, "error", err)
		return dir, nil
	}

	g.logger.InfoContext(ctx, "repository cloned", "url", url, "path", absPath)
	return absPath, nil
}
