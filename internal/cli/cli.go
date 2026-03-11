package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"

	"go-mod-updater/internal/models"
	"go-mod-updater/internal/service"
)

type ICLI interface {
	Start(args []string) error
}

type CLI struct {
	svc    service.IService
	out    io.Writer
	logger *slog.Logger
}

//nolint:iface // mocking
func NewCLI(out io.Writer, svc service.IService, logger *slog.Logger) ICLI {
	return &CLI{
		svc:    svc,
		out:    out,
		logger: logger,
	}
}

func (c *CLI) Start(args []string) error {
	fs := flag.NewFlagSet("mod-updater", flag.ExitOnError)
	timeout := fs.Int("t", 30, "Timeout in seconds")
	workers := fs.Int("w", 1, "Number of parallel workers per module")

	if *workers < 1 {
		_, _ = fmt.Fprint(c.out, "the number of workers must be greater than 0\n")
		return ErrNumWork
	}

	if *timeout < 1 {
		_, _ = fmt.Fprint(c.out, "timeout must be greater than 0\n")
		return ErrTimeout
	}

	fs.Usage = func() {
		_, _ = fmt.Fprintf(c.out, "Usage: mod-updater [flags] <github-url>\n")
		_, _ = fmt.Fprintf(c.out, "\nFlags:\n")
		fs.PrintDefaults()
		_, _ = fmt.Fprintf(c.out, "\nExample:\n")
		_, _ = fmt.Fprintf(c.out, "  mod-updater https://github.com/user/repo\n")
	}

	if err := fs.Parse(args); err != nil {
		_, _ = fmt.Fprintf(c.out, "parse flags: %s\n", err)
		return fmt.Errorf("parse flags: %w", err)
	}

	repoURL := fs.Arg(0)
	if repoURL == "" {
		fs.Usage()
		_, _ = fmt.Fprint(c.out, "repository URL is required\n")
		return ErrURLReq
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(*timeout)*time.Second)
	defer cancel()

	c.logger.InfoContext(ctx, "starting analysis", "repo", repoURL, "timeout", *timeout, "workers", *workers)

	reports, err := c.svc.Run(ctx, repoURL, *workers)
	if err != nil {
		c.logger.ErrorContext(ctx, "service error", "error", err)
		_, _ = fmt.Fprintf(c.out, "service error: %s\n", err)
		return fmt.Errorf("service error: %w", err)
	}

	c.printReports(reports)
	c.logger.InfoContext(ctx, "analysis completed", "modules_found", len(reports))

	return nil
}

func (c *CLI) printReports(reports []*models.Report) {
	if len(reports) == 0 {
		_, _ = fmt.Fprintln(c.out, "No modules found in repository")
		return
	}

	for i, r := range reports {
		if i > 0 {
			_, _ = fmt.Fprintln(c.out)
			_, _ = fmt.Fprintln(c.out, strings.Repeat("─", 80))
			_, _ = fmt.Fprintln(c.out)
		}

		if r.FilePath != "" {
			if relPath := getRelativePath(r.FilePath, r.ModuleName); relPath != "" {
				_, _ = fmt.Fprintf(c.out, "%s\n\n", relPath)
			}
		}

		_, _ = fmt.Fprintf(c.out, "Module: %s\n", r.ModuleName)
		if r.GoVersion != "" {
			_, _ = fmt.Fprintf(c.out, "Go Version: %s\n", r.GoVersion)
		}
		_, _ = fmt.Fprintln(c.out)

		if len(r.Updatable) == 0 {
			_, _ = fmt.Fprintln(c.out, "All dependencies are up to date")
			continue
		}

		_, _ = fmt.Fprintf(c.out, "Updatable dependencies (%d):\n\n", len(r.Updatable))
		_, _ = fmt.Fprintf(c.out, "%-50s %-15s %-15s\n", "PACKAGE", "CURRENT", "LATEST")
		_, _ = fmt.Fprintln(c.out, strings.Repeat("-", 80))

		for _, dep := range r.Updatable {
			_, _ = fmt.Fprintf(c.out, "%-50s %-15s %-15s\n", dep.Path, dep.Current, dep.Latest)
		}
	}
}

func getRelativePath(fullPath, moduleName string) string {
	if fullPath == "" {
		return ""
	}
	if strings.HasSuffix(fullPath, "/go.mod") {
		dir := strings.TrimSuffix(fullPath, "/go.mod")
		if idx := strings.LastIndex(dir, moduleName); idx != -1 {
			if len(dir) > 50 {
				return "..." + dir[len(dir)-50:]
			}
			return dir
		}
		return fullPath
	}
	return fullPath
}
