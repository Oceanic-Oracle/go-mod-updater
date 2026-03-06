package service

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"go-mod-updater/internal/infra/checker"
	"go-mod-updater/internal/infra/fs"
	"go-mod-updater/internal/infra/git"
	"go-mod-updater/internal/models"
	"golang.org/x/mod/modfile"
	"golang.org/x/mod/semver"
	"golang.org/x/sync/errgroup"
)

type IService interface {
	Run(ctx context.Context, url string, workers int) ([]*models.Report, error)
}

type Service struct {
	gitInfra     git.IGit
	fsInfra      fs.IFS
	checkerInfra checker.IChecker
	logger       *slog.Logger
}

//nolint:iface //mocking
func NewService(gitInfra git.IGit, fsInfra fs.IFS, checkerInfra checker.IChecker, logger *slog.Logger) IService {
	return &Service{
		gitInfra:     gitInfra,
		fsInfra:      fsInfra,
		checkerInfra: checkerInfra,
		logger:       logger,
	}
}

func (s *Service) Run(ctx context.Context, url string, workers int) ([]*models.Report, error) {
	repoPath, err := s.gitInfra.Clone(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %w", ErrCloneFailed, url, err)
	}
	defer func() { _ = s.fsInfra.Remove(ctx, repoPath) }()

	modFiles := s.fsInfra.FindGoModFiles(ctx, repoPath)
	if len(modFiles) == 0 {
		return nil, ErrNoGoModFound
	}

	s.logger.InfoContext(ctx, "processing modules", "count", len(modFiles), "workers", workers)

	var reports []*models.Report
	var mu sync.Mutex

	var g errgroup.Group
	sem := make(chan struct{}, workers)

	for _, modPath := range modFiles {
		sem <- struct{}{}

		g.Go(func() error {
			defer func() { <-sem }()

			report, err := s.processModule(ctx, modPath, workers)
			if err != nil {
				s.logger.WarnContext(ctx, "failed to process module", "path", modPath, "error", err)
				return nil
			}

			mu.Lock()
			reports = append(reports, report)
			mu.Unlock()

			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}

	s.logger.InfoContext(ctx, "modules processed", "successful", len(reports))
	return reports, nil
}

func (s *Service) processModule(ctx context.Context, modFilePath string, workers int) (*models.Report, error) {
	content, err := s.fsInfra.ReadFile(ctx, modFilePath)
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %w", ErrReadFailed, modFilePath, err)
	}

	parsed, err := modfile.Parse(modFilePath, content, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %w", ErrParseFailed, modFilePath, err)
	}
	defer parsed.Cleanup()

	moduleName := parsed.Module.Mod.Path
	goVersion := ""
	if parsed.Go != nil {
		goVersion = parsed.Go.Version
	}

	deps := make([]models.Dependency, 0, len(parsed.Require))
	for _, req := range parsed.Require {
		if req.Indirect {
			continue
		}
		deps = append(deps, models.Dependency{
			Path:    req.Mod.Path,
			Current: req.Mod.Version,
		})
	}

	updatable := s.checkDependencies(ctx, deps, workers)

	return &models.Report{
		ModuleName: moduleName,
		GoVersion:  goVersion,
		FilePath:   modFilePath,
		Updatable:  updatable,
	}, nil
}

func (s *Service) checkDependencies(ctx context.Context, deps []models.Dependency, workers int) []models.Dependency {
	if len(deps) == 0 {
		return nil
	}
	if workers <= 0 {
		workers = 1
	}

	var g errgroup.Group
	var mu sync.Mutex
	var updatable []models.Dependency
	semaphore := make(chan struct{}, workers)

	for _, dep := range deps {
		semaphore <- struct{}{}

		g.Go(func() error {
			defer func() { <-semaphore }()

			latest, err := s.checkerInfra.GetLatestVersion(ctx, dep.Path)
			if err != nil {
				s.logger.DebugContext(ctx, "skip dependency", "package", dep.Path, "reason", err)
				return nil
			}

			if semver.Compare(latest, dep.Current) > 0 {
				mu.Lock()
				updatable = append(updatable, models.Dependency{
					Path:    dep.Path,
					Current: dep.Current,
					Latest:  latest,
				})
				mu.Unlock()
			}
			return nil
		})
	}

	_ = g.Wait()
	return updatable
}
