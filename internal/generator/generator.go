package generator

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/template"
	"unicode"

	"github.com/akinolaemmanuel49/sketchstack/internal/manifest"
	"github.com/akinolaemmanuel49/sketchstack/internal/registry"
)

//go:embed all:templates
var templateFS embed.FS

// ProjectConfig holds all configuration options for project generation.
type ProjectConfig struct {
	OutputDir   string          `json:"outputDir,omitempty"`
	ProjectName string          `json:"projectName"`
	ModulePath  string          `json:"modulePath,omitempty"`
	Language    string          `json:"language"`
	Framework   string          `json:"framework"`
	Database    string          `json:"database"`
	Driver      string          `json:"driver,omitempty"`
	Async       bool            `json:"async,omitempty"`
	Pydantic    bool            `json:"pydantic,omitempty"`
	DRF         bool            `json:"drf,omitempty"`
	Features    map[string]bool `json:"features"`

	// Derived helper fields for templates
	Stack       string `json:"-"`
	PackageName string `json:"-"`
	TitleName   string `json:"-"`
	HasAuth     bool   `json:"-"`
	HasUser     bool   `json:"-"`
	HasDocker   bool   `json:"-"`
	HasPostgres bool   `json:"-"`
	HasMongo    bool   `json:"-"`
	HasDB       bool   `json:"-"`
	IsAsync     bool   `json:"-"`
	UsePydantic bool   `json:"-"`
	UseDRF      bool   `json:"-"`
}

// RenderResult holds in-memory rendered files and their source ownership.
type RenderResult struct {
	Config       *ProjectConfig
	Files        map[string][]byte
	BaseFiles    map[string]string
	FeatureFiles map[string]map[string]string
}

// GenerateResult describes the result of writing a scaffolded project to disk.
type GenerateResult struct {
	OutputDir string
	Manifest  *manifest.Manifest
	FileCount int
}

// NormalizeConfig fills defaults, normalizes IDs, and populates derived template helpers.
func NormalizeConfig(in *ProjectConfig) (*ProjectConfig, error) {
	if in == nil {
		return nil, fmt.Errorf("project config is required")
	}

	cfg := *in
	cfg.ProjectName = strings.TrimSpace(cfg.ProjectName)
	if cfg.ProjectName == "" {
		return nil, fmt.Errorf("project name is required")
	}
	baseName := filepath.Base(cfg.ProjectName)
	if cfg.OutputDir == "" {
		cfg.OutputDir = cfg.ProjectName
	}
	cfg.ProjectName = baseName

	if cfg.Language == "" {
		cfg.Language = "go"
	}
	cfg.Language = strings.ToLower(strings.TrimSpace(cfg.Language))

	if cfg.Framework == "" {
		if lang, ok := registry.GetLanguage(cfg.Language); ok && len(lang.Frameworks) > 0 {
			cfg.Framework = lang.Frameworks[0].ID
		}
	}
	cfg.Framework = strings.ToLower(strings.TrimSpace(cfg.Framework))

	// Normalize features map
	normFeatures := make(map[string]bool)
	for k, v := range cfg.Features {
		if !v {
			continue
		}
		id := registry.NormalizeFeatureID(k)
		switch id {
		case registry.DBPostgres:
			if cfg.Database == "" || cfg.Database == registry.DBNone {
				cfg.Database = registry.DBPostgres
			}
		case registry.DBMongo:
			if cfg.Database == "" || cfg.Database == registry.DBNone {
				cfg.Database = registry.DBMongo
			}
		default:
			normFeatures[id] = true
		}
	}
	cfg.Features = normFeatures

	if cfg.Database == "" {
		cfg.Database = registry.DBNone
	}
	cfg.Database = strings.ToLower(strings.TrimSpace(cfg.Database))

	if err := registry.ValidateSelection(cfg.Language, cfg.Framework, cfg.Database, cfg.Driver); err != nil {
		return nil, err
	}

	if cfg.Database != registry.DBNone && cfg.Driver == "" {
		cfg.Driver = registry.DefaultDriver(cfg.Language, cfg.Framework, cfg.Database)
	}
	cfg.Driver = strings.ToLower(strings.TrimSpace(cfg.Driver))

	if lang, ok := registry.GetLanguage(cfg.Language); ok && lang.NeedsModulePath && strings.TrimSpace(cfg.ModulePath) == "" {
		cfg.ModulePath = cfg.ProjectName
	}

	// Auth depends on User module
	if cfg.Features[registry.FeatureAuth] {
		cfg.Features[registry.FeatureUser] = true
	}

	if fw, ok := registry.GetFramework(cfg.Language, cfg.Framework); ok {
		cfg.Stack = fw.Name
	} else {
		cfg.Stack = cfg.Framework
	}

	cfg.PackageName = toSnakeIdentifier(cfg.ProjectName)
	cfg.TitleName = toPascalIdentifier(cfg.ProjectName)
	cfg.HasAuth = cfg.Features[registry.FeatureAuth]
	cfg.HasUser = cfg.Features[registry.FeatureUser]
	cfg.HasDocker = cfg.Features[registry.FeatureDocker]
	cfg.HasPostgres = cfg.Database == registry.DBPostgres
	cfg.HasMongo = cfg.Database == registry.DBMongo
	cfg.HasDB = cfg.HasPostgres || cfg.HasMongo
	cfg.IsAsync = cfg.Async
	cfg.UsePydantic = cfg.Pydantic
	cfg.UseDRF = cfg.DRF

	// FastAPI always uses Pydantic
	if cfg.Language == "python" && cfg.Framework == "fastapi" {
		cfg.UsePydantic = true
		cfg.Pydantic = true
	}

	return &cfg, nil
}

// RenderToMemory renders all base and feature templates for cfg without writing to disk.
func RenderToMemory(in *ProjectConfig) (*RenderResult, error) {
	cfg, err := NormalizeConfig(in)
	if err != nil {
		return nil, err
	}

	res := &RenderResult{
		Config:       cfg,
		Files:        make(map[string][]byte),
		BaseFiles:    make(map[string]string),
		FeatureFiles: make(map[string]map[string]string),
	}

	baseDir := fmt.Sprintf("templates/%s/%s/base", cfg.Language, cfg.Framework)
	baseRendered, err := renderTemplateDir(baseDir, cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to render base templates: %w", err)
	}
	for rel, content := range baseRendered {
		res.Files[rel] = content
		res.BaseFiles[rel] = manifest.HashBytes(content)
	}

	for _, feat := range activeFeatureOrder(cfg) {
		featDir := fmt.Sprintf("templates/%s/%s/features/%s", cfg.Language, cfg.Framework, feat)
		featRendered, err := renderTemplateDir(featDir, cfg)
		if err != nil {
			return nil, fmt.Errorf("failed to render %s templates: %w", feat, err)
		}
		if len(featRendered) == 0 {
			continue
		}
		res.FeatureFiles[feat] = make(map[string]string, len(featRendered))
		for rel, content := range featRendered {
			res.Files[rel] = content
			res.FeatureFiles[feat][rel] = manifest.HashBytes(content)
		}
	}

	return res, nil
}

// RenderBaseToMemory renders only the base template files for cfg.
func RenderBaseToMemory(in *ProjectConfig) (map[string][]byte, error) {
	cfg, err := NormalizeConfig(in)
	if err != nil {
		return nil, err
	}
	baseDir := fmt.Sprintf("templates/%s/%s/base", cfg.Language, cfg.Framework)
	return renderTemplateDir(baseDir, cfg)
}

// RenderFeatureToMemory renders only the specified feature's template files for cfg.
func RenderFeatureToMemory(in *ProjectConfig, feature string) (map[string][]byte, error) {
	cfg, err := NormalizeConfig(in)
	if err != nil {
		return nil, err
	}
	featDir := fmt.Sprintf("templates/%s/%s/features/%s", cfg.Language, cfg.Framework, feature)
	return renderTemplateDir(featDir, cfg)
}

// Generate creates a new project on disk and writes .sketchstack.json.
func Generate(in *ProjectConfig) (*GenerateResult, error) {
	res, err := RenderToMemory(in)
	if err != nil {
		return nil, err
	}
	cfg := res.Config

	if _, err := os.Stat(cfg.OutputDir); err == nil {
		return nil, fmt.Errorf("directory %s already exists", cfg.OutputDir)
	}

	if err := os.MkdirAll(cfg.OutputDir, 0o755); err != nil {
		return nil, fmt.Errorf("failed to create destination directory: %w", err)
	}

	for rel, content := range res.Files {
		destPath := filepath.Join(cfg.OutputDir, filepath.FromSlash(rel))
		if err := writeFile(destPath, content); err != nil {
			return nil, err
		}
	}

	m := BuildManifest(res)
	if err := manifest.Write(cfg.OutputDir, m); err != nil {
		return nil, err
	}

	return &GenerateResult{
		OutputDir: cfg.OutputDir,
		Manifest:  m,
		FileCount: len(res.Files),
	}, nil
}

// BuildManifest constructs a Manifest from a RenderResult.
func BuildManifest(res *RenderResult) *manifest.Manifest {
	cfg := res.Config
	var enabled []string
	for k, v := range cfg.Features {
		if v {
			enabled = append(enabled, k)
		}
	}
	if cfg.HasPostgres {
		enabled = append(enabled, registry.DBPostgres)
	} else if cfg.HasMongo {
		enabled = append(enabled, registry.DBMongo)
	}
	sort.Strings(enabled)

	return &manifest.Manifest{
		Version:     manifest.CurrentVersion,
		Language:    cfg.Language,
		Framework:   cfg.Framework,
		ProjectName: cfg.ProjectName,
		ModulePath:  cfg.ModulePath,
		Database:    cfg.Database,
		Driver:      cfg.Driver,
		Options: manifest.Options{
			Async:    cfg.IsAsync,
			Pydantic: cfg.UsePydantic,
			DRF:      cfg.UseDRF,
		},
		Features:     enabled,
		BaseFiles:    res.BaseFiles,
		FeatureFiles: res.FeatureFiles,
	}
}

func activeFeatureOrder(cfg *ProjectConfig) []string {
	var order []string
	if cfg.HasPostgres {
		order = append(order, registry.DBPostgres)
	} else if cfg.HasMongo {
		order = append(order, registry.DBMongo)
	}
	if cfg.HasUser {
		order = append(order, registry.FeatureUser)
	}
	if cfg.HasAuth {
		order = append(order, registry.FeatureAuth)
	}
	if cfg.HasDocker {
		order = append(order, registry.FeatureDocker)
	}
	return order
}

func renderTemplateDir(srcDir string, cfg *ProjectConfig) (map[string][]byte, error) {
	if _, err := templateFS.ReadDir(srcDir); err != nil {
		return nil, nil // Skip non-existent feature directories
	}

	out := make(map[string][]byte)
	err := fs.WalkDir(templateFS, srcDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("error walking path %s: %w", path, err)
		}
		if d.IsDir() {
			return nil
		}

		relPath := strings.TrimPrefix(path, srcDir+"/")
		content, err := templateFS.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read embedded file %s: %w", path, err)
		}

		if strings.HasSuffix(relPath, ".tmpl") {
			relPath = strings.TrimSuffix(relPath, ".tmpl")
			rendered, err := executeTemplate(path, content, cfg)
			if err != nil {
				return err
			}
			out[relPath] = rendered
			return nil
		}

		out[relPath] = content
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func executeTemplate(srcPath string, content []byte, cfg *ProjectConfig) ([]byte, error) {
	funcMap := template.FuncMap{
		"toLower": strings.ToLower,
		"toUpper": strings.ToUpper,
		"hasFeature": func(feature string) bool {
			return cfg.Features[registry.NormalizeFeatureID(feature)]
		},
		"dbType": func() string {
			if cfg.HasPostgres {
				return registry.DBPostgres
			}
			if cfg.HasMongo {
				return registry.DBMongo
			}
			return ""
		},
	}

	tmpl, err := template.New(filepath.Base(srcPath)).Funcs(funcMap).Parse(string(content))
	if err != nil {
		return nil, fmt.Errorf("failed to parse template %s: %w", srcPath, err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, cfg); err != nil {
		return nil, fmt.Errorf("failed to execute template %s: %w", srcPath, err)
	}
	return buf.Bytes(), nil
}

func writeFile(destPath string, content []byte) error {
	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return fmt.Errorf("failed to create directory for %s: %w", destPath, err)
	}
	if err := os.WriteFile(destPath, content, 0o644); err != nil {
		return fmt.Errorf("failed to write file %s: %w", destPath, err)
	}
	return nil
}

func toSnakeIdentifier(s string) string {
	var b strings.Builder
	prevUnderscore := false
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			prevUnderscore = false
		} else if !prevUnderscore && b.Len() > 0 {
			b.WriteByte('_')
			prevUnderscore = true
		}
	}
	res := strings.Trim(b.String(), "_")
	if res == "" {
		return "app"
	}
	if unicode.IsDigit(rune(res[0])) {
		return "app_" + res
	}
	return res
}

func toPascalIdentifier(s string) string {
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		runes := []rune(p)
		runes[0] = unicode.ToUpper(runes[0])
		b.WriteString(string(runes))
	}
	if b.Len() == 0 {
		return "App"
	}
	return b.String()
}
