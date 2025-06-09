package generator

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

//go:embed templates/go/*
var templateFS embed.FS

// ProjectConfig holds all the configuration options for project generation
type ProjectConfig struct {
	ProjectName string          // Base project name (e.g., "myapp")
	ModulePath  string          // Go module path (e.g., "github.com/user/myapp")
	Stack       string          // Selected stack ("Fiber" or "Gin")
	Features    map[string]bool // Feature toggles from TUI

	// Derived helper fields for templates
	HasAuth     bool // Whether JWT Auth is enabled
	HasUser     bool // Whether User Module is enabled
	HasPostgres bool // Whether PostgreSQL is selected
	HasMongo    bool // Whether MongoDB is selected
	HasDB       bool // Whether any database is selected
}

// NewProjectConfig creates a ProjectConfig from the TUI model data
func NewProjectConfig(modulePath, projectName, stack string, features map[string]bool) *ProjectConfig {
	baseName := filepath.Base(projectName)

	config := &ProjectConfig{
		ProjectName: baseName,
		ModulePath:  modulePath,
		Stack:       stack,
		Features:    features,

		// Derive helper booleans for easier template usage
		HasAuth:     features["JWT Auth"],
		HasUser:     features["User Module"],
		HasPostgres: features["PostgreSQL"],
		HasMongo:    features["MongoDB"],
	}

	// Set HasDB if either database option is selected
	config.HasDB = config.HasPostgres || config.HasMongo

	return config
}

// Generate creates a new project based on the provided configuration
func Generate(modulePath, projectName, stack string, features map[string]bool) error {
	config := NewProjectConfig(modulePath, projectName, stack, features)

	// DEBUG: Print configuration
	fmt.Printf("DEBUG: Generating project with config:\n")
	fmt.Printf("  ProjectName: %s\n", config.ProjectName)
	fmt.Printf("  ModulePath: %s\n", config.ModulePath)
	fmt.Printf("  Stack: %s\n", config.Stack)
	fmt.Printf("  Features: %+v\n", config.Features)
	fmt.Printf("  HasAuth: %t\n", config.HasAuth)
	fmt.Printf("  HasUser: %t\n", config.HasUser)
	fmt.Printf("  HasPostgres: %t\n", config.HasPostgres)
	fmt.Printf("  HasMongo: %t\n", config.HasMongo)
	fmt.Printf("  HasDB: %t\n", config.HasDB)

	// Determine the base template directory based on selected stack
	var baseTemplateDir string
	switch strings.ToLower(stack) {
	case "fiber":
		baseTemplateDir = "templates/go/fiber"
	case "gin":
		baseTemplateDir = "templates/go/gin"
	default:
		baseTemplateDir = "templates/go/fiber" // fallback
	}

	fmt.Printf("DEBUG: Using base template directory: %s\n", baseTemplateDir)

	// Create the destination directory
	destDir := config.ProjectName
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return fmt.Errorf("failed to create destination directory: %w", err)
	}

	fmt.Printf("DEBUG: Created destination directory: %s\n", destDir)

	// Process the base template structure first
	baseDir := filepath.Join(baseTemplateDir, "base")
	fmt.Printf("DEBUG: Processing base templates from: %s\n", baseDir)
	if err := processTemplateDirFS(templateFS, baseDir, destDir, config); err != nil {
		return fmt.Errorf("failed to process base templates: %w", err)
	}

	// Conditionally process feature-specific templates
	if config.HasAuth {
		authDir := filepath.Join(baseTemplateDir, "features", "auth")
		fmt.Printf("DEBUG: Processing auth templates from: %s\n", authDir)
		if err := processTemplateDirFS(templateFS, authDir, destDir, config); err != nil {
			return fmt.Errorf("failed to process auth templates: %w", err)
		}
	} else {
		fmt.Printf("DEBUG: Skipping auth templates (HasAuth=false)\n")
	}

	if config.HasUser {
		userDir := filepath.Join(baseTemplateDir, "features", "user")
		fmt.Printf("DEBUG: Processing user templates from: %s\n", userDir)
		if err := processTemplateDirFS(templateFS, userDir, destDir, config); err != nil {
			return fmt.Errorf("failed to process user templates: %w", err)
		}
	} else {
		fmt.Printf("DEBUG: Skipping user templates (HasUser=false)\n")
	}

	// Handle database-specific templates
	if config.HasPostgres {
		dbDir := filepath.Join(baseTemplateDir, "features", "postgres")
		fmt.Printf("DEBUG: Processing postgres templates from: %s\n", dbDir)
		if err := processTemplateDirFS(templateFS, dbDir, destDir, config); err != nil {
			return fmt.Errorf("failed to process postgres templates: %w", err)
		}
	} else if config.HasMongo {
		dbDir := filepath.Join(baseTemplateDir, "features", "mongo")
		fmt.Printf("DEBUG: Processing mongo templates from: %s\n", dbDir)
		if err := processTemplateDirFS(templateFS, dbDir, destDir, config); err != nil {
			return fmt.Errorf("failed to process mongo templates: %w", err)
		}
	} else {
		fmt.Printf("DEBUG: Skipping database templates (no DB selected)\n")
	}

	fmt.Printf("DEBUG: Project generation completed successfully\n")
	return nil
}

// processTemplateDirFS walks through an embedded template directory and processes all files
func processTemplateDirFS(fsys embed.FS, srcDir, destDir string, config *ProjectConfig) error {
	// Check if the source directory exists
	_, err := fsys.ReadDir(srcDir)
	if err != nil {
		fmt.Printf("DEBUG: Template directory does not exist: %s\n", srcDir)
		return nil // Skip non-existent feature directories
	}

	fmt.Printf("DEBUG: Processing template directory: %s\n", srcDir)

	fileCount := 0
	return fs.WalkDir(fsys, srcDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("error walking path %s: %w", path, err)
		}

		// Calculate relative path from source to maintain directory structure
		relPath, err := filepath.Rel(srcDir, path)
		if err != nil {
			return fmt.Errorf("failed to calculate relative path: %w", err)
		}

		destPath := filepath.Join(destDir, relPath)

		// Create directories as needed
		if d.IsDir() {
			fmt.Printf("DEBUG: Creating directory: %s\n", destPath)
			return os.MkdirAll(destPath, 0o755)
		}

		fileCount++
		fmt.Printf("DEBUG: Processing file %d: %s -> %s\n", fileCount, path, destPath)

		// Read the file from embedded FS
		content, err := fsys.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read embedded file %s: %w", path, err)
		}

		// Process template files (.tmpl extension)
		if strings.HasSuffix(path, ".tmpl") {
			return processTemplateContent(path, destPath, content, config)
		}

		// Copy non-template files directly (e.g., static assets)
		return writeFile(destPath, content)
	})
}

// processTemplateContent handles template content processing
func processTemplateContent(srcPath, destPath string, content []byte, config *ProjectConfig) error {
	fmt.Printf("DEBUG: Processing template file: %s\n", srcPath)

	// Remove .tmpl extension from destination filename
	if strings.HasSuffix(destPath, ".tmpl") {
		destPath = destPath[:len(destPath)-5]
	}

	fmt.Printf("DEBUG: Template output path: %s\n", destPath)

	// Create custom template functions for more complex logic
	funcMap := template.FuncMap{
		"toLower": strings.ToLower,
		"toUpper": strings.ToUpper,
		"hasFeature": func(feature string) bool {
			return config.Features[feature]
		},
		"dbType": func() string {
			if config.HasPostgres {
				return "postgres"
			} else if config.HasMongo {
				return "mongo"
			}
			return ""
		},
	}

	// Parse the template with custom functions
	tmpl, err := template.New(filepath.Base(srcPath)).Funcs(funcMap).Parse(string(content))
	if err != nil {
		return fmt.Errorf("failed to parse template %s: %w", srcPath, err)
	}

	// Create destination directory if it doesn't exist
	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return fmt.Errorf("failed to create directory for %s: %w", destPath, err)
	}

	// Create the destination file
	outFile, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("failed to create output file %s: %w", destPath, err)
	}
	defer outFile.Close()

	// Execute the template with our configuration data
	if err := tmpl.Execute(outFile, config); err != nil {
		return fmt.Errorf("failed to execute template %s: %w", srcPath, err)
	}

	fmt.Printf("DEBUG: Successfully generated: %s\n", destPath)
	return nil
}

// writeFile writes content to a file
func writeFile(destPath string, content []byte) error {
	fmt.Printf("DEBUG: Writing static file: %s\n", destPath)

	// Create destination directory if it doesn't exist
	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return fmt.Errorf("failed to create directory for %s: %w", destPath, err)
	}

	if err := os.WriteFile(destPath, content, 0o644); err != nil {
		return fmt.Errorf("failed to write file %s: %w", destPath, err)
	}

	fmt.Printf("DEBUG: Successfully wrote: %s\n", destPath)
	return nil
}
