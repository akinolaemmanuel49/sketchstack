package generator

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/akinolaemmanuel49/sketchstack/internal/manifest"
	"github.com/akinolaemmanuel49/sketchstack/internal/registry"
)

func TestGeneratePythonStacks(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 not available in PATH")
	}

	cases := []struct {
		name string
		cfg  ProjectConfig
	}{
		{"fastapi_async_sqlalchemy_all", ProjectConfig{
			ProjectName: "fast-api", Language: "python", Framework: "fastapi",
			Database: registry.DBPostgres, Driver: "sqlalchemy", Async: true,
			Features: map[string]bool{registry.FeatureAuth: true, registry.FeatureUser: true, registry.FeatureDocker: true},
		}},
		{"fastapi_sync_psycopg_user", ProjectConfig{
			ProjectName: "fast-sync", Language: "python", Framework: "fastapi",
			Database: registry.DBPostgres, Driver: "psycopg", Async: false,
			Features: map[string]bool{registry.FeatureUser: true},
		}},
		{"fastapi_mongo_motor", ProjectConfig{
			ProjectName: "fast-motor", Language: "python", Framework: "fastapi",
			Database: registry.DBMongo, Driver: "motor", Async: true,
			Features: map[string]bool{registry.FeatureAuth: true},
		}},
		{"fastapi_mongo_beanie", ProjectConfig{
			ProjectName: "fast-beanie", Language: "python", Framework: "fastapi",
			Database: registry.DBMongo, Driver: "beanie", Async: true,
			Features: map[string]bool{registry.FeatureUser: true},
		}},
		{"flask_pydantic_pg_all", ProjectConfig{
			ProjectName: "flask-pyd", Language: "python", Framework: "flask",
			Database: registry.DBPostgres, Driver: "sqlalchemy", Pydantic: true, Async: false,
			Features: map[string]bool{registry.FeatureAuth: true, registry.FeatureUser: true, registry.FeatureDocker: true},
		}},
		{"flask_dataclass_async_mongo", ProjectConfig{
			ProjectName: "flask-dc", Language: "python", Framework: "flask",
			Database: registry.DBMongo, Driver: "pymongo", Pydantic: false, Async: true,
			Features: map[string]bool{registry.FeatureUser: true},
		}},
		{"django_minimal_no_drf", ProjectConfig{
			ProjectName: "dj-min", Language: "python", Framework: "django",
			Database: registry.DBPostgres, Driver: "django-orm", DRF: false, Async: false,
			Features: map[string]bool{registry.FeatureAuth: true, registry.FeatureUser: true, registry.FeatureDocker: true},
		}},
		{"django_drf_mongo", ProjectConfig{
			ProjectName: "dj-drf", Language: "python", Framework: "django",
			Database: registry.DBMongo, Driver: "pymongo", DRF: true, Async: true,
			Features: map[string]bool{registry.FeatureUser: true},
		}},
	}

	rootTmp := t.TempDir()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			outDir := filepath.Join(rootTmp, tc.name)
			cfg := tc.cfg
			cfg.OutputDir = outDir
			res, err := Generate(&cfg)
			if err != nil {
				t.Fatalf("Generate failed: %v", err)
			}
			m, err := manifest.Read(outDir)
			if err != nil {
				t.Fatalf("manifest.Read failed: %v", err)
			}
			if m.Language != "python" || m.Framework != tc.cfg.Framework {
				t.Fatalf("unexpected manifest: %+v", m)
			}
			if _, ok := res.Manifest.BaseFiles["pyproject.toml"]; !ok {
				t.Fatalf("expected pyproject.toml in BaseFiles")
			}
			if _, ok := res.Manifest.BaseFiles["requirements.txt"]; !ok {
				t.Fatalf("expected requirements.txt in BaseFiles")
			}
			if tc.cfg.Framework == "django" && !tc.cfg.DRF {
				reqBytes, err := os.ReadFile(filepath.Join(outDir, "requirements.txt"))
				if err != nil {
					t.Fatalf("failed to read requirements.txt: %v", err)
				}
				if strings.Contains(string(reqBytes), "djangorestframework") {
					t.Fatalf("expected no djangorestframework when DRF=false")
				}
			}
		})
	}

	// Batch syntax check all generated .py files with python3 ast.parse
	cmd := exec.Command("python3", "-c", `
import ast, pathlib, sys
root = pathlib.Path(sys.argv[1])
count = 0
for p in root.rglob("*.py"):
    ast.parse(p.read_text(encoding="utf-8"), filename=str(p))
    count += 1
assert count > 0, "no python files checked"
print(f"Verified {count} Python files")
`, rootTmp)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Python syntax check failed: %v\n%s", err, string(out))
	}
}
