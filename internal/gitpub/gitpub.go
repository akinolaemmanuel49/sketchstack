package gitpub

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const DefaultBranch = "main"

// PublishOptions configures GitHub repository creation and push.
type PublishOptions struct {
	Dir           string
	RepoName      string
	Description   string
	Visibility    string // "private" or "public"
	Branch        string // defaults to "main"
	CommitMessage string
	Token         string
	APIBaseURL    string // optional override for testing
}

// DefaultCommitMessage returns a clean initial commit message for a scaffolded project.
func DefaultCommitMessage(lang, framework string) string {
	if lang != "" && framework != "" {
		return fmt.Sprintf("chore: initial scaffold via sketchstack (%s/%s)", lang, framework)
	}
	return "chore: initial scaffold via sketchstack"
}

// InitRepo initializes a git repository in dir on branch (default "main") and creates an initial commit.
func InitRepo(dir, branch, commitMessage string) error {
	if strings.TrimSpace(branch) == "" {
		branch = DefaultBranch
	}
	if strings.TrimSpace(commitMessage) == "" {
		commitMessage = DefaultCommitMessage("", "")
	}

	if _, err := os.Stat(filepath.Join(dir, ".git")); os.IsNotExist(err) {
		if out, err := runGit(dir, "init", "-b", branch); err != nil {
			return fmt.Errorf("git init failed: %w (%s)", err, out)
		}
	}

	// Ensure local git user config exists in isolated environments if unset
	if _, err := runGit(dir, "config", "user.name"); err != nil {
		_, _ = runGit(dir, "config", "user.name", "SketchStack")
		_, _ = runGit(dir, "config", "user.email", "sketchstack@users.noreply.github.com")
	}

	if out, err := runGit(dir, "add", "."); err != nil {
		return fmt.Errorf("git add failed: %w (%s)", err, out)
	}

	if out, err := runGit(dir, "commit", "-m", commitMessage); err != nil {
		if !strings.Contains(out, "nothing to commit") {
			return fmt.Errorf("git commit failed: %w (%s)", err, out)
		}
	}
	return nil
}

// PublishGitHub creates a GitHub repository and pushes the local branch.
func PublishGitHub(opts PublishOptions) (string, error) {
	if opts.Dir == "" {
		opts.Dir = "."
	}
	if strings.TrimSpace(opts.Branch) == "" {
		opts.Branch = DefaultBranch
	}
	if strings.TrimSpace(opts.RepoName) == "" {
		abs, err := filepath.Abs(opts.Dir)
		if err != nil {
			return "", err
		}
		opts.RepoName = filepath.Base(abs)
	}
	if opts.Visibility == "" {
		opts.Visibility = "private"
	}

	if err := InitRepo(opts.Dir, opts.Branch, opts.CommitMessage); err != nil {
		return "", err
	}

	token := strings.TrimSpace(opts.Token)
	if token == "" {
		token = strings.TrimSpace(os.Getenv("GITHUB_TOKEN"))
	}

	if token != "" {
		return publishViaAPI(opts, token)
	}
	return publishViaGH(opts)
}

func publishViaAPI(opts PublishOptions, token string) (string, error) {
	apiBase := strings.TrimRight(opts.APIBaseURL, "/")
	if apiBase == "" {
		apiBase = "https://api.github.com"
	}

	payload := map[string]any{
		"name":        opts.RepoName,
		"private":     strings.ToLower(opts.Visibility) != "public",
		"description": opts.Description,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest(http.MethodPost, apiBase+"/user/repos", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("GitHub API request failed: %w", err)
	}
	defer resp.Body.Close()

	respBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("GitHub API returned %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}

	var parsed struct {
		HTMLURL  string `json:"html_url"`
		CloneURL string `json:"clone_url"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return "", err
	}

	// Skip remote push only when using a mock API server in tests
	if opts.APIBaseURL == "" && parsed.CloneURL != "" {
		_, _ = runGit(opts.Dir, "remote", "remove", "origin")
		if out, err := runGit(opts.Dir, "remote", "add", "origin", parsed.CloneURL); err != nil {
			return parsed.HTMLURL, fmt.Errorf("git remote add failed: %w (%s)", err, out)
		}
		if out, err := runGit(opts.Dir, "push", "-u", "origin", opts.Branch); err != nil {
			return parsed.HTMLURL, fmt.Errorf("git push failed: %w (%s)", err, out)
		}
	}

	return parsed.HTMLURL, nil
}

func publishViaGH(opts PublishOptions) (string, error) {
	if _, err := exec.LookPath("gh"); err != nil {
		return "", fmt.Errorf("neither GITHUB_TOKEN is set nor is `gh` CLI installed")
	}
	visFlag := "--private"
	if strings.ToLower(opts.Visibility) == "public" {
		visFlag = "--public"
	}
	args := []string{"repo", "create", opts.RepoName, visFlag, "--source=.", "--remote=origin", "--push"}
	if opts.Description != "" {
		args = append(args, "--description", opts.Description)
	}
	cmd := exec.Command("gh", args...)
	cmd.Dir = opts.Dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("gh repo create failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

func runGit(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}
