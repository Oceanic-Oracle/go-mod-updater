package pkg

import (
	"fmt"
	"io"
	"log/slog"
	"os"
)

func SetupLogger(logPath string) (logger *slog.Logger, clean func()) {
	out := io.Discard
	clean = func() {}

	if logPath != "" {
		//nolint:gosec // not user input
		file, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to open log file %s: %v. Logging to stderr.\n", logPath, err)
		} else {
			out = file
			clean = func() {
				_ = file.Close()
			}
		}
	}

	return slog.New(slog.NewJSONHandler(out, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})), clean
}
