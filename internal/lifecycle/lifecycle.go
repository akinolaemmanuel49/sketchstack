package lifecycle

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/akinolaemmanuel49/sketchstack/internal/generator"
	"github.com/akinolaemmanuel49/sketchstack/internal/manifest"
	"github.com/akinolaemmanuel49/sketchstack/internal/registry"
)

// AddOptions configures AddFeature behavior.
type AddOptions struct {
	Driver string
	Force  bool
}

// RemoveOptions configures RemoveFeature behavior.
type RemoveOptions struct {
	Force bool
}

// LifecycleReport summarizes changes and warnings from add/remove operations.
type LifecycleReport struct {
	Feature        string
	AddedFiles     []string
	RemovedFiles   []string
	UpdatedBase    []string
	SkippedBase    []string
	DependentWarns []string
	Warnings       []string
}

func configFromManifest(m *manifest.Manifest) *generator.ProjectConfig {
	features := make(map[string]bool)
	for _, f := range m.Features {
		if f != registry.DBPostgres && f != registry.DBMongo {
			features[f] = true
		}
	}
	return &generator.ProjectConfig{
		OutputDir:   ".",
		ProjectName: m.ProjectName,
		ModulePath:  m.ModulePath,
		Language:    m.Language,
		Framework:   m.Framework,
		Database:    m.Database,
		Driver:      m.Driver,
		Async:       m.Options.Async,
		Pydantic:    m.Options.Pydantic,
		DRF:         m.Options.DRF,
		Features:    features,
	}
}

// AddFeature adds a feature to an existing SketchStack project.
func AddFeature(dir, feature string, opts AddOptions) (*LifecycleReport, error) {
	m, err := manifest.Read(dir)
	if err != nil {
		return nil, err
	}

	featID := registry.NormalizeFeatureID(feature)
	report := &LifecycleReport{Feature: featID}

	if featID == registry.DBPostgres || featID == registry.DBMongo {
		if m.Database == featID {
			return nil, fmt.Errorf("database %s is already enabled", featID)
		}
		if m.Database != "" && m.Database != registry.DBNone {
			return nil, fmt.Errorf("database %s is already active; remove it before switching to %s", m.Database, featID)
		}
		m.Database = featID
		if opts.Driver != "" {
			m.Driver = opts.Driver
		} else {
			m.Driver = registry.DefaultDriver(m.Language, m.Framework, featID)
		}
	} else {
		spec, ok := registry.GetFeature(featID)
		if !ok {
			return nil, fmt.Errorf("unknown feature %q", feature)
		}
		if slices.Contains(m.Features, featID) {
			return nil, fmt.Errorf("feature %q is already enabled", featID)
		}
		for _, dep := range spec.DependsOn {
			if !slices.Contains(m.Features, dep) {
				report.Warnings = append(report.Warnings, fmt.Sprintf("feature %q depends on %q; enabling %q as well", featID, dep, dep))
				if err := addSingleFeature(dir, m, dep, report); err != nil {
					return nil, err
				}
			}
		}
	}

	if err := addSingleFeature(dir, m, featID, report); err != nil {
		return nil, err
	}

	if err := refreshBaseFiles(dir, m, opts.Force, report); err != nil {
		return nil, err
	}

	if err := manifest.Write(dir, m); err != nil {
		return nil, err
	}
	return report, nil
}

func addSingleFeature(dir string, m *manifest.Manifest, featID string, report *LifecycleReport) error {
	cfg := configFromManifest(m)
	if featID != registry.DBPostgres && featID != registry.DBMongo {
		cfg.Features[featID] = true
	}

	files, err := generator.RenderFeatureToMemory(cfg, featID)
	if err != nil {
		return err
	}

	if m.FeatureFiles[featID] == nil {
		m.FeatureFiles[featID] = make(map[string]string)
	}
	for rel, content := range files {
		dest := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dest, content, 0o644); err != nil {
			return err
		}
		m.FeatureFiles[featID][rel] = manifest.HashBytes(content)
		report.AddedFiles = append(report.AddedFiles, rel)
	}
	if !slices.Contains(m.Features, featID) {
		m.Features = append(m.Features, featID)
		slices.Sort(m.Features)
	}
	return nil
}

// RemoveFeature removes a feature and its tracked files from an existing SketchStack project.
func RemoveFeature(dir, feature string, opts RemoveOptions) (*LifecycleReport, error) {
	m, err := manifest.Read(dir)
	if err != nil {
		return nil, err
	}

	featID := registry.NormalizeFeatureID(feature)
	report := &LifecycleReport{Feature: featID}

	if !slices.Contains(m.Features, featID) {
		return nil, fmt.Errorf("feature %q is not enabled in this project", featID)
	}

	// Check dependency graph
	deps := registry.DependentFeatures(featID, m.Features)
	if len(deps) > 0 {
		msg := fmt.Sprintf("enabled feature(s) [%s] depend on %q", strings.Join(deps, ", "), featID)
		report.DependentWarns = append(report.DependentWarns, msg)
		if !opts.Force {
			return report, fmt.Errorf("%s; pass --force to proceed with destructive removal", msg)
		}
	}

	// Track files to delete
	tracked := m.FeatureFiles[featID]
	for rel := range tracked {
		report.RemovedFiles = append(report.RemovedFiles, rel)
	}
	slices.Sort(report.RemovedFiles)

	if !opts.Force && len(report.RemovedFiles) > 0 {
		return report, fmt.Errorf("destructive removal of %d file(s) requires confirmation or --force", len(report.RemovedFiles))
	}

	for _, rel := range report.RemovedFiles {
		target := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.Remove(target); err != nil && !os.IsNotExist(err) {
			return report, fmt.Errorf("failed to remove %s: %w", rel, err)
		}
		pruneEmptyParents(filepath.Dir(target), dir)
	}
	delete(m.FeatureFiles, featID)

	var nextFeatures []string
	for _, f := range m.Features {
		if f != featID {
			nextFeatures = append(nextFeatures, f)
		}
	}
	m.Features = nextFeatures

	if featID == registry.DBPostgres || featID == registry.DBMongo {
		m.Database = registry.DBNone
		m.Driver = ""
	}

	if err := refreshBaseFiles(dir, m, opts.Force, report); err != nil {
		return report, err
	}

	if err := manifest.Write(dir, m); err != nil {
		return report, err
	}
	return report, nil
}

func refreshBaseFiles(dir string, m *manifest.Manifest, force bool, report *LifecycleReport) error {
	cfg := configFromManifest(m)
	baseFiles, err := generator.RenderBaseToMemory(cfg)
	if err != nil {
		return err
	}
	for rel, content := range baseFiles {
		expectedHash, tracked := m.BaseFiles[rel]
		if tracked {
			modified, exists, err := manifest.CheckModified(dir, rel, expectedHash)
			if err != nil {
				return err
			}
			if exists && modified && !force {
				report.SkippedBase = append(report.SkippedBase, rel)
				report.Warnings = append(report.Warnings, fmt.Sprintf("skipped modified base file %s (use --force to overwrite)", rel))
				continue
			}
		}
		dest := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dest, content, 0o644); err != nil {
			return err
		}
		m.BaseFiles[rel] = manifest.HashBytes(content)
		report.UpdatedBase = append(report.UpdatedBase, rel)
	}
	return nil
}

func pruneEmptyParents(dir, stopAt string) {
	cleanStop := filepath.Clean(stopAt)
	for {
		cleanDir := filepath.Clean(dir)
		if cleanDir == cleanStop || cleanDir == "." || cleanDir == string(filepath.Separator) {
			return
		}
		entries, err := os.ReadDir(cleanDir)
		if err != nil || len(entries) > 0 {
			return
		}
		_ = os.Remove(cleanDir)
		dir = filepath.Dir(cleanDir)
	}
}
