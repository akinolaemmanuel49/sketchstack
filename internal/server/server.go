package server

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/akinolaemmanuel49/sketchstack/internal/generator"
	"github.com/akinolaemmanuel49/sketchstack/internal/gitpub"
	"github.com/akinolaemmanuel49/sketchstack/internal/manifest"
	"github.com/akinolaemmanuel49/sketchstack/internal/registry"
)

// Options configures the SketchStack HTTP server.
type Options struct {
	CORSOrigin string
	StaticDir  string
}

// PreviewFile represents a single rendered file in /api/preview.
type PreviewFile struct {
	Path    string `json:"path"`
	Content string `json:"content"`
	Size    int    `json:"size"`
}

// PublishRequest is the payload for POST /api/publish.
type PublishRequest struct {
	Config        generator.ProjectConfig `json:"config"`
	RepoName      string                  `json:"repoName"`
	Visibility    string                  `json:"visibility"`
	Branch        string                  `json:"branch"`
	CommitMessage string                  `json:"commitMessage"`
	GitHubToken   string                  `json:"githubToken"`
}

// NewHandler constructs the HTTP handler with all API routes and optional static serving.
func NewHandler(opts Options) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("GET /api/stacks", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"languages": registry.AllLanguages(),
			"features":  registry.AllFeatures(),
		})
	})

	mux.HandleFunc("POST /api/preview", func(w http.ResponseWriter, r *http.Request) {
		var cfg generator.ProjectConfig
		if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid JSON payload: "+err.Error())
			return
		}
		res, err := generator.RenderToMemory(&cfg)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		paths := make([]string, 0, len(res.Files))
		for p := range res.Files {
			paths = append(paths, p)
		}
		sort.Strings(paths)

		files := make([]PreviewFile, 0, len(paths))
		for _, p := range paths {
			content := string(res.Files[p])
			files = append(files, PreviewFile{
				Path:    p,
				Content: content,
				Size:    len(res.Files[p]),
			})
		}
		writeJSON(w, http.StatusOK, map[string]any{"files": files})
	})

	mux.HandleFunc("POST /api/generate", func(w http.ResponseWriter, r *http.Request) {
		var cfg generator.ProjectConfig
		if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid JSON payload: "+err.Error())
			return
		}
		res, err := generator.RenderToMemory(&cfg)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)

		paths := make([]string, 0, len(res.Files))
		for p := range res.Files {
			paths = append(paths, p)
		}
		sort.Strings(paths)

		for _, p := range paths {
			f, err := zw.Create(p)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			if _, err := f.Write(res.Files[p]); err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
		}

		m := generator.BuildManifest(res)
		mBytes, err := json.MarshalIndent(m, "", "  ")
		if err == nil {
			if mf, err := zw.Create(manifest.FileName); err == nil {
				_, _ = mf.Write(append(mBytes, '\n'))
			}
		}

		if err := zw.Close(); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		filename := res.Config.ProjectName + ".zip"
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(buf.Bytes())
	})

	mux.HandleFunc("POST /api/publish", func(w http.ResponseWriter, r *http.Request) {
		var req PublishRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid JSON payload: "+err.Error())
			return
		}

		tmpRoot, err := os.MkdirTemp("", "sketchstack-pub-*")
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer os.RemoveAll(tmpRoot)

		projName := strings.TrimSpace(req.Config.ProjectName)
		if projName == "" {
			projName = "sketchstack-app"
			req.Config.ProjectName = projName
		}
		outDir := filepath.Join(tmpRoot, filepath.Base(projName))
		req.Config.OutputDir = outDir

		res, err := generator.Generate(&req.Config)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		branch := strings.TrimSpace(req.Branch)
		if branch == "" {
			branch = gitpub.DefaultBranch
		}
		commitMsg := strings.TrimSpace(req.CommitMessage)
		if commitMsg == "" {
			commitMsg = gitpub.DefaultCommitMessage(res.Manifest.Language, res.Manifest.Framework)
		}
		repoName := strings.TrimSpace(req.RepoName)
		if repoName == "" {
			repoName = res.Manifest.ProjectName
		}

		repoURL, err := gitpub.PublishGitHub(gitpub.PublishOptions{
			Dir:           outDir,
			RepoName:      repoName,
			Visibility:    req.Visibility,
			Branch:        branch,
			CommitMessage: commitMsg,
			Token:         req.GitHubToken,
		})
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{
			"repoUrl":       repoURL,
			"branch":        branch,
			"commitMessage": commitMsg,
		})
	})

	if opts.StaticDir != "" {
		if info, err := os.Stat(opts.StaticDir); err == nil && info.IsDir() {
			mux.Handle("/", http.FileServer(http.Dir(opts.StaticDir)))
		}
	}

	return withCORS(mux, opts.CORSOrigin)
}

func withCORS(next http.Handler, origin string) http.Handler {
	if origin == "" {
		origin = "*"
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
