package checker_test

import (
	"strings"
	"testing"

	"go-mod-updater/internal/infra/checker"
	"go-mod-updater/pkg"
)

func TestChecker_GetLatestVersion(t *testing.T) {
	logger, clean := pkg.SetupLogger("")
	defer clean()

	c := checker.NewChecker(logger).(*checker.Checker)

	t.Run("redis go-redis returns version", func(t *testing.T) {
		version, err := c.GetLatestVersion(t.Context(), "github.com/redis/go-redis/v9")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if version == "" || !strings.HasPrefix(version, "v") {
			t.Errorf("expected version starting with 'v', got %q", version)
		}
	})

	t.Run("gqlgen returns version", func(t *testing.T) {
		version, err := c.GetLatestVersion(t.Context(), "github.com/99designs/gqlgen")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if version == "" || !strings.HasPrefix(version, "v") {
			t.Errorf("expected version starting with 'v', got %q", version)
		}
	})

	t.Run("nonexistent module returns error", func(t *testing.T) {
		_, err := c.GetLatestVersion(t.Context(), "github.com/not-exist-module-sdbsbdsafda")
		if err == nil {
			t.Fatal("expected error for non-existent module")
		}
		if !strings.Contains(err.Error(), checker.ErrModuleNotFound.Error()) {
			t.Errorf("expected 'module not found' error, but got: %v", err)
		}
	})
}
