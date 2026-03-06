package main

import (
	"os"

	"go-mod-updater/internal/cli"
	"go-mod-updater/internal/infra/checker"
	"go-mod-updater/internal/infra/fs"
	"go-mod-updater/internal/infra/git"
	"go-mod-updater/internal/service"
	"go-mod-updater/pkg"
)

func main() {
	logPath := ""
	var cliArgs []string
	args := os.Args[1:]

	for i := 0; i < len(args); i++ {
		if args[i] == "-l" && i+1 < len(args) {
			logPath = args[i+1]
			i++
		} else {
			cliArgs = append(cliArgs, args[i])
		}
	}

	logger, clean := pkg.SetupLogger(logPath)
	defer clean()

	gitInfra := git.NewGit(logger)
	fsInfra := fs.NewFS(logger)
	checkerInfra := checker.NewChecker(logger)

	svc := service.NewService(gitInfra, fsInfra, checkerInfra, logger)

	_ = cli.NewCLI(os.Stdout, svc, logger).Start(cliArgs)
}
