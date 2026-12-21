package cmd

import (
	"fmt"

	"github.com/akinolaemmanuel49/sketchstack/internal/gitpub"
	"github.com/akinolaemmanuel49/sketchstack/internal/manifest"
	"github.com/spf13/cobra"
)

var (
	pubDir           string
	pubRepo          string
	pubBranch        string
	pubVisibility    string
	pubCommitMessage string
	pubToken         string
)

var publishCmd = &cobra.Command{
	Use:   "publish",
	Short: "Initialize git (default branch: main) and publish the project to GitHub",
	RunE: func(cmd *cobra.Command, args []string) error {
		commitMsg := pubCommitMessage
		if commitMsg == "" {
			if m, err := manifest.Read(pubDir); err == nil {
				commitMsg = gitpub.DefaultCommitMessage(m.Language, m.Framework)
			} else {
				commitMsg = gitpub.DefaultCommitMessage("", "")
			}
		}

		url, err := gitpub.PublishGitHub(gitpub.PublishOptions{
			Dir:           pubDir,
			RepoName:      pubRepo,
			Visibility:    pubVisibility,
			Branch:        pubBranch,
			CommitMessage: commitMsg,
			Token:         pubToken,
		})
		if err != nil {
			return err
		}
		fmt.Printf("Published to GitHub (%s): %s\n", pubBranch, url)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(publishCmd)
	publishCmd.Flags().StringVar(&pubDir, "dir", ".", "Project directory to publish")
	publishCmd.Flags().StringVar(&pubRepo, "repo", "", "GitHub repository name (defaults to directory name)")
	publishCmd.Flags().StringVar(&pubBranch, "branch", gitpub.DefaultBranch, "Initial git branch name")
	publishCmd.Flags().StringVar(&pubVisibility, "visibility", "private", "Repository visibility (private or public)")
	publishCmd.Flags().StringVar(&pubCommitMessage, "commit-message", "", "Initial commit message")
	publishCmd.Flags().StringVar(&pubToken, "token", "", "GitHub token (defaults to GITHUB_TOKEN env or gh CLI)")
}
