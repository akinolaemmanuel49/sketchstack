package generator

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/akinolaemmanuel49/sketchstack/internal/manifest"
	"github.com/akinolaemmanuel49/sketchstack/internal/registry"
)

func TestGenerateGoStacks(t *testing.T) {
	frameworks := []string{"fiber", "gin", "echo", "chi", "nethttp"}
	combos := []struct {
		name     string
		db       string
		driver   string
		features map[string]bool
	}{
		{"minimal", registry.DBNone, "", map[string]bool{}},
		{"user-memory", registry.DBNone, "", map[string]bool{registry.FeatureUser: true}},
		{"auth-memory", registry.DBNone, "", map[string]bool{registry.FeatureAuth: true}},
		{"pg-sqlx-all", registry.DBPostgres, "sqlx", map[string]bool{registry.FeatureAuth: true, registry.FeatureUser: true, registry.FeatureDocker: true}},
		{"pg-pgx-user", registry.DBPostgres, "pgx", map[string]bool{registry.FeatureUser: true}},
		{"pg-gorm-auth", registry.DBPostgres, "gorm", map[string]bool{registry.FeatureAuth: true, registry.FeatureDocker: true}},
		{"mongo-all", registry.DBMongo, "mongo-driver", map[string]bool{registry.FeatureAuth: true, registry.FeatureUser: true, registry.FeatureDocker: true}},
	}

	fset := token.NewFileSet()
	for _, fw := range frameworks {
		for _, c := range combos {
			t.Run(fw+"_"+c.name, func(t *testing.T) {
				outDir := filepath.Join(t.TempDir(), "app")
				res, err := Generate(&ProjectConfig{
					OutputDir:   outDir,
					ProjectName: "my-app",
					ModulePath:  "github.com/test/my-app",
					Language:    "go",
					Framework:   fw,
					Database:    c.db,
					Driver:      c.driver,
					Features:    c.features,
				})
				if err != nil {
					t.Fatalf("Generate failed: %v", err)
				}

				// Verify .sketchstack.json manifest exists and is valid
				m, err := manifest.Read(outDir)
				if err != nil {
					t.Fatalf("manifest.Read failed: %v", err)
				}
				if m.Language != "go" || m.Framework != fw {
					t.Fatalf("unexpected manifest lang/fw: %s/%s", m.Language, m.Framework)
				}
				if _, ok := res.Manifest.BaseFiles[".env.example"]; !ok {
					t.Fatalf("expected dotfile .env.example to be embedded and generated")
				}

				// Parse every generated .go file
				err = filepath.Walk(outDir, func(path string, info os.FileInfo, walkErr error) error {
					if walkErr != nil {
						return walkErr
					}
					if !info.IsDir() && strings.HasSuffix(path, ".go") {
						if _, parseErr := parser.ParseFile(fset, path, nil, parser.AllErrors); parseErr != nil {
							t.Errorf("invalid Go syntax in %s: %v", path, parseErr)
						}
					}
					return nil
				})
				if err != nil {
					t.Fatalf("walk failed: %v", err)
				}
			})
		}
	}
}
