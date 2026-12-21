/*
Copyright © 2025 AKINOLA ABIODUN E. <akinolaemmanuel49@gmail.com>
*/
package cmd

import (
	"fmt"
	"os"

	"github.com/akinolaemmanuel49/sketchstack/internal/generator"
	"github.com/akinolaemmanuel49/sketchstack/internal/gitpub"
	"github.com/akinolaemmanuel49/sketchstack/internal/registry"
	"github.com/akinolaemmanuel49/sketchstack/internal/tui"
	"github.com/spf13/cobra"
)

var (
	flagLang           string
	flagFramework      string
	flagName           string
	flagModule         string
	flagOutput         string
	flagDB             string
	flagDriver         string
	flagAuth           bool
	flagUser           bool
	flagDocker         bool
	flagAsync          bool
	flagPydantic       bool
	flagDRF            bool
	flagNonInteractive bool
	flagGit            bool
	flagPublish        bool
	flagBranch         string
	flagCommitMessage  string
	flagVisibility     string
	flagRepo           string
)

// initCmd scaffolds a new project
var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a new backend project",
	Long: `Initialize a new backend project interactively via TUI, or non-interactively using flags.

Example:
  sketchstack init --lang go --framework echo --name myapi --module github.com/me/myapi --db postgres --driver pgx --auth --user --docker`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if flagNonInteractive || (flagLang != "" && flagName != "") {
			cfg := &generator.ProjectConfig{
				OutputDir:   flagOutput,
				ProjectName: flagName,
				ModulePath:  flagModule,
				Language:    flagLang,
				Framework:   flagFramework,
				Database:    flagDB,
				Driver:      flagDriver,
				Async:       flagAsync,
				Pydantic:    flagPydantic,
				DRF:         flagDRF,
				Features: map[string]bool{
					registry.FeatureAuth:   flagAuth,
					registry.FeatureUser:   flagUser,
					registry.FeatureDocker: flagDocker,
				},
			}
			res, err := generator.Generate(cfg)
			if err != nil {
				return err
			}
			fmt.Printf("Generated %s (%s/%s) in %s (%d files)\n",
				res.Manifest.ProjectName,
				res.Manifest.Language,
				res.Manifest.Framework,
				res.OutputDir,
				res.FileCount,
			)
			commitMsg := flagCommitMessage
			if commitMsg == "" {
				commitMsg = gitpub.DefaultCommitMessage(res.Manifest.Language, res.Manifest.Framework)
			}
			if flagPublish {
				repoName := flagRepo
				if repoName == "" {
					repoName = res.Manifest.ProjectName
				}
				url, err := gitpub.PublishGitHub(gitpub.PublishOptions{
					Dir:           res.OutputDir,
					RepoName:      repoName,
					Visibility:    flagVisibility,
					Branch:        flagBranch,
					CommitMessage: commitMsg,
				})
				if err != nil {
					return err
				}
				fmt.Printf("Published to GitHub (%s): %s\n", flagBranch, url)
			} else if flagGit {
				if err := gitpub.InitRepo(res.OutputDir, flagBranch, commitMsg); err != nil {
					return err
				}
				fmt.Printf("Initialized git repository on branch %q\n", flagBranch)
			}
			return nil
		}

		if err := tui.Start(); err != nil {
			fmt.Fprintln(os.Stderr, "TUI failed:", err)
			return err
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(initCmd)

	initCmd.Flags().StringVar(&flagLang, "lang", "", "Language (go, python, typescript)")
	initCmd.Flags().StringVar(&flagFramework, "framework", "", "Framework (e.g. fiber, gin, echo, chi, nethttp)")
	initCmd.Flags().StringVar(&flagName, "name", "", "Project name")
	initCmd.Flags().StringVar(&flagModule, "module", "", "Go module path (e.g. github.com/user/app)")
	initCmd.Flags().StringVar(&flagOutput, "output", "", "Output directory (defaults to project name)")
	initCmd.Flags().StringVar(&flagDB, "db", "none", "Database (none, postgres, mongo)")
	initCmd.Flags().StringVar(&flagDriver, "driver", "", "Database driver/ORM")
	initCmd.Flags().BoolVar(&flagAuth, "auth", false, "Include JWT authentication")
	initCmd.Flags().BoolVar(&flagUser, "user", false, "Include User CRUD module")
	initCmd.Flags().BoolVar(&flagDocker, "docker", false, "Include Dockerfile and docker-compose.yml")
	initCmd.Flags().BoolVar(&flagAsync, "async", false, "Use async runtime/handlers where supported (Python)")
	initCmd.Flags().BoolVar(&flagPydantic, "pydantic", false, "Use Pydantic schemas/settings where optional (Flask)")
	initCmd.Flags().BoolVar(&flagDRF, "drf", false, "Use Django REST Framework (Django)")
	initCmd.Flags().BoolVar(&flagNonInteractive, "non-interactive", false, "Run without TUI using flags")
	initCmd.Flags().BoolVar(&flagGit, "git", false, "Initialize a git repository with an initial commit")
	initCmd.Flags().BoolVar(&flagPublish, "publish", false, "Initialize git and publish repository to GitHub")
	initCmd.Flags().StringVar(&flagBranch, "branch", gitpub.DefaultBranch, "Initial git branch name")
	initCmd.Flags().StringVar(&flagCommitMessage, "commit-message", "", "Initial git commit message")
	initCmd.Flags().StringVar(&flagVisibility, "visibility", "private", "GitHub repository visibility (private or public)")
	initCmd.Flags().StringVar(&flagRepo, "repo", "", "GitHub repository name (defaults to project name)")
}
