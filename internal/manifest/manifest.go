package manifest

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const (
	// FileName is the manifest file stored in generated project roots.
	FileName       = ".sketchstack.json"
	CurrentVersion = "1"
)

// Options stores stack-specific boolean options in the project manifest.
type Options struct {
	Async    bool `json:"async,omitempty"`
	Pydantic bool `json:"pydantic,omitempty"`
	DRF      bool `json:"drf,omitempty"`
}

// Manifest tracks the configuration and generated files of a SketchStack project.
type Manifest struct {
	Version      string                       `json:"version"`
	Language     string                       `json:"language"`
	Framework    string                       `json:"framework"`
	ProjectName  string                       `json:"projectName"`
	ModulePath   string                       `json:"modulePath,omitempty"`
	Database     string                       `json:"database"`
	Driver       string                       `json:"driver,omitempty"`
	Options      Options                      `json:"options"`
	Features     []string                     `json:"features"`
	BaseFiles    map[string]string            `json:"baseFiles"`
	FeatureFiles map[string]map[string]string `json:"featureFiles"`
}

// HashBytes returns the lowercase hex SHA-256 digest of data.
func HashBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// Read loads and parses .sketchstack.json from dir.
func Read(dir string) (*Manifest, error) {
	path := filepath.Join(dir, FileName)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read %s: %w", FileName, err)
	}
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("failed to parse %s: %w", FileName, err)
	}
	if m.BaseFiles == nil {
		m.BaseFiles = map[string]string{}
	}
	if m.FeatureFiles == nil {
		m.FeatureFiles = map[string]map[string]string{}
	}
	return &m, nil
}

// Write serializes m to .sketchstack.json in dir.
func Write(dir string, m *Manifest) error {
	if m.Version == "" {
		m.Version = CurrentVersion
	}
	if m.BaseFiles == nil {
		m.BaseFiles = map[string]string{}
	}
	if m.FeatureFiles == nil {
		m.FeatureFiles = map[string]map[string]string{}
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal %s: %w", FileName, err)
	}
	data = append(data, '\n')
	path := filepath.Join(dir, FileName)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("failed to write %s: %w", FileName, err)
	}
	return nil
}

// CheckModified compares the on-disk file at dir/relPath against expectedHash.
func CheckModified(dir, relPath, expectedHash string) (modified bool, exists bool, err error) {
	path := filepath.Join(dir, relPath)
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, false, nil
		}
		return false, false, err
	}
	return HashBytes(data) != expectedHash, true, nil
}
