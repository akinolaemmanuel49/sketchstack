package lifecycle

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/akinolaemmanuel49/sketchstack/internal/generator"
	"github.com/akinolaemmanuel49/sketchstack/internal/manifest"
	"github.com/akinolaemmanuel49/sketchstack/internal/registry"
)

func TestAddAndRemoveFeatures(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "app")
	_, err := generator.Generate(&generator.ProjectConfig{
		OutputDir:   dir,
		ProjectName: "my-app",
		ModulePath:  "github.com/test/my-app",
		Language:    "go",
		Framework:   "echo",
		Database:    registry.DBNone,
		Features:    map[string]bool{},
	})
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	// Add auth (auto-enables user dependency)
	rep, err := AddFeature(dir, "auth", AddOptions{})
	if err != nil {
		t.Fatalf("AddFeature(auth) failed: %v", err)
	}
	if len(rep.Warnings) == 0 {
		t.Fatalf("expected dependency warning when adding auth without user")
	}

	m, err := manifest.Read(dir)
	if err != nil {
		t.Fatalf("manifest.Read failed: %v", err)
	}
	if !slices.Contains(m.Features, "auth") || !slices.Contains(m.Features, "user") {
		t.Fatalf("expected auth and user in manifest features, got %v", m.Features)
	}

	// Modify a base file and add docker -> should warn and skip modified base file
	mainPath := filepath.Join(dir, "main.go")
	if err := os.WriteFile(mainPath, []byte("// user modified\n"), 0o644); err != nil {
		t.Fatalf("write main.go: %v", err)
	}
	dockerRep, err := AddFeature(dir, "docker", AddOptions{})
	if err != nil {
		t.Fatalf("AddFeature(docker) failed: %v", err)
	}
	if !slices.Contains(dockerRep.SkippedBase, "main.go") {
		t.Fatalf("expected main.go to be skipped when modified, got %v", dockerRep.SkippedBase)
	}

	// Removing user while auth is enabled should fail without Force and report dependent warning
	remRep, err := RemoveFeature(dir, "user", RemoveOptions{Force: false})
	if err == nil {
		t.Fatalf("expected error removing user without Force while auth is enabled")
	}
	if len(remRep.DependentWarns) == 0 {
		t.Fatalf("expected DependentWarns when removing user while auth is enabled")
	}

	// Force removal should delete tracked user files
	remRep, err = RemoveFeature(dir, "user", RemoveOptions{Force: true})
	if err != nil {
		t.Fatalf("RemoveFeature(user, Force: true) failed: %v", err)
	}
	if len(remRep.RemovedFiles) == 0 {
		t.Fatalf("expected removed files to be listed")
	}
	for _, rel := range remRep.RemovedFiles {
		if _, err := os.Stat(filepath.Join(dir, rel)); !os.IsNotExist(err) {
			t.Fatalf("expected %s to be deleted", rel)
		}
	}
}
