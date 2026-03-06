package git_test

import (
	"os"
	"strings"
	"testing"

	"go-mod-updater/internal/infra/git"
	"go-mod-updater/pkg"
)

func TestGit_Clone_RealRepos(t *testing.T) {
	logger, clean := pkg.SetupLogger("")
	defer clean()

	g := git.NewGit(logger)

	t.Run("clone url-shortener repo", func(t *testing.T) {
		path, err := g.Clone(t.Context(), "https://github.com/Oceanic-Oracle/url-shortener")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if path == "" {
			t.Fatal("expected non-empty path")
		}
		defer func() { _ = os.RemoveAll(path) }()
	})

	t.Run("clone MailQt repo (no go.mod)", func(t *testing.T) {
		path, err := g.Clone(t.Context(), "https://github.com/Oceanic-Oracle/MailQt")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if path == "" {
			t.Fatal("expected non-empty path")
		}
		defer func() { _ = os.RemoveAll(path) }()
	})

	t.Run("nonexistent repo returns error", func(t *testing.T) {
		_, err := g.Clone(t.Context(), "https://github.com/not-exist-repo-ljfvdbhfdssfddb")
		if err == nil {
			t.Fatal("expected error for non-existent repo")
		}
		if !strings.Contains(err.Error(), "clone failed") {
			t.Errorf("expected 'clone failed' error, got: %v", err)
		}
	})
}
