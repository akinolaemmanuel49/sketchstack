package generator

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/akinolaemmanuel49/sketchstack/internal/manifest"
	"github.com/akinolaemmanuel49/sketchstack/internal/registry"
)

func TestGenerateTypeScriptStacks(t *testing.T) {
	frameworks := []string{"nestjs", "express", "fastify", "hono"}
	combos := []struct {
		name     string
		db       string
		driver   string
		features map[string]bool
	}{
		{"minimal", registry.DBNone, "", map[string]bool{}},
		{"prisma_all", registry.DBPostgres, "prisma", map[string]bool{registry.FeatureAuth: true, registry.FeatureUser: true, registry.FeatureDocker: true}},
		{"drizzle_user", registry.DBPostgres, "drizzle", map[string]bool{registry.FeatureUser: true}},
		{"typeorm_auth", registry.DBPostgres, "typeorm", map[string]bool{registry.FeatureAuth: true}},
		{"mongoose_all", registry.DBMongo, "mongoose", map[string]bool{registry.FeatureAuth: true, registry.FeatureUser: true, registry.FeatureDocker: true}},
		{"mongodb_user", registry.DBMongo, "mongodb", map[string]bool{registry.FeatureUser: true}},
	}

	for _, fw := range frameworks {
		for _, c := range combos {
			t.Run(fw+"_"+c.name, func(t *testing.T) {
				outDir := filepath.Join(t.TempDir(), "app")
				_, err := Generate(&ProjectConfig{
					OutputDir:   outDir,
					ProjectName: "ts-app",
					Language:    "typescript",
					Framework:   fw,
					Database:    c.db,
					Driver:      c.driver,
					Features:    c.features,
				})
				if err != nil {
					t.Fatalf("Generate failed: %v", err)
				}

				m, err := manifest.Read(outDir)
				if err != nil {
					t.Fatalf("manifest.Read failed: %v", err)
				}
				if m.Language != "typescript" || m.Framework != fw {
					t.Fatalf("unexpected manifest: %+v", m)
				}

				for _, jsonFile := range []string{"package.json", "tsconfig.json"} {
					data, err := os.ReadFile(filepath.Join(outDir, jsonFile))
					if err != nil {
						t.Fatalf("failed to read %s: %v", jsonFile, err)
					}
					var parsed map[string]any
					if err := json.Unmarshal(data, &parsed); err != nil {
						t.Fatalf("invalid JSON in %s:\n%s\nerr: %v", jsonFile, string(data), err)
					}
				}
			})
		}
	}
}
