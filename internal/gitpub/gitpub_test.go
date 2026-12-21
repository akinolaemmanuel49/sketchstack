package gitpub

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitRepoDefaultMainBranch(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# test\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	msg := DefaultCommitMessage("python", "fastapi")
	if err := InitRepo(dir, "", msg); err != nil {
		t.Fatalf("InitRepo failed: %v", err)
	}

	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git rev-parse failed: %v (%s)", err, string(out))
	}
	if got := strings.TrimSpace(string(out)); got != "main" {
		t.Fatalf("expected default branch 'main', got %q", got)
	}

	logCmd := exec.Command("git", "log", "-1", "--pretty=%s")
	logCmd.Dir = dir
	logOut, err := logCmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git log failed: %v", err)
	}
	if got := strings.TrimSpace(string(logOut)); got != msg {
		t.Fatalf("expected commit message %q, got %q", msg, got)
	}
}

func TestPublishGitHubAPI(t *testing.T) {
	var gotAuth string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"html_url":  "https://github.com/test/my-repo",
			"clone_url": "https://github.com/test/my-repo.git",
		})
	}))
	defer srv.Close()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# repo\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	url, err := PublishGitHub(PublishOptions{
		Dir:        dir,
		RepoName:   "my-repo",
		Visibility: "private",
		Token:      "test-token",
		APIBaseURL: srv.URL,
	})
	if err != nil {
		t.Fatalf("PublishGitHub failed: %v", err)
	}
	if url != "https://github.com/test/my-repo" {
		t.Fatalf("unexpected url: %s", url)
	}
	if gotAuth != "Bearer test-token" {
		t.Fatalf("unexpected Authorization header: %s", gotAuth)
	}
	if gotBody["name"] != "my-repo" || gotBody["private"] != true {
		t.Fatalf("unexpected payload: %+v", gotBody)
	}
}
