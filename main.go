/*
Copyright © 2025 AKINOLA ABIODUN E. <akinolaemmanuel49@gmail.com>
*/
package main

import (
	"github.com/akinolaemmanuel49/sketchstack/cmd"
)

func main() {
	cmd.Execute()
}

// # Server Configuration
// export PORT=8000
// # MongoDB Configuration
// export MONGO_URI=mongodb://localhost:27017
// export MONGO_DATABASE=example
// # JWT Configuration
// export JWT_SECRET=your-super-secret-jwt-key-change-in-production
// export JWT_EXPIRES_IN=24h

// # Application Configuration
// export APP_ENV=development
// export LOG_LEVEL=debug

// air

///////////////

// package main

// import (
// 	"fmt"
// 	"log"
// 	"os"
// 	"path/filepath"

// 	"github.com/akinolaemmanuel49/sketchstack/internal/generator" // Replace with your actual module path
// )

// func main() {
// 	// Test configuration - simulate what your TUI would pass
// 	features := map[string]bool{
// 		"JWT Auth":    true,
// 		"User Module": true,
// 		"PostgreSQL":  false,
// 		"MongoDB":     true,
// 	}

// 	modulePath := "example"
// 	projectName := "example"
// 	stack := "Fiber"

// 	fmt.Println("=== DEBUG TEST ===")
// 	fmt.Printf("Current working directory: %s\n", getCurrentDir())

// 	// Check if template directories exist
// 	checkTemplateStructure()

// 	// Run the generator
// 	fmt.Println("\n=== RUNNING GENERATOR ===")
// 	if err := generator.Generate(modulePath, projectName, stack, features); err != nil {
// 		log.Fatalf("Generator failed: %v", err)
// 	}

// 	fmt.Println("\n=== GENERATION COMPLETE ===")
// 	fmt.Println("Check the generated files in the test-project directory")
// }

// func getCurrentDir() string {
// 	dir, err := os.Getwd()
// 	if err != nil {
// 		return "unknown"
// 	}
// 	return dir
// }

// func checkTemplateStructure() {
// 	fmt.Println("\n=== CHECKING TEMPLATE STRUCTURE ===")

// 	basePath := "internal/generator/templates/go/fiber"

// 	// Check base templates
// 	baseDir := filepath.Join(basePath, "base")
// 	if exists, files := checkDir(baseDir); exists {
// 		fmt.Printf("✓ Base templates found: %v\n", files)
// 	} else {
// 		fmt.Printf("✗ Base templates missing: %s\n", baseDir)
// 	}

// 	// Check feature templates
// 	features := []string{"auth", "user", "postgres", "mongo"}
// 	for _, feature := range features {
// 		featureDir := filepath.Join(basePath, "features", feature)
// 		if exists, files := checkDir(featureDir); exists {
// 			fmt.Printf("✓ %s templates found: %v\n", feature, files)
// 		} else {
// 			fmt.Printf("✗ %s templates missing: %s\n", feature, featureDir)
// 		}
// 	}
// }

// func checkDir(path string) (bool, []string) {
// 	var files []string

// 	err := filepath.Walk(path, func(walkPath string, info os.FileInfo, err error) error {
// 		if err != nil {
// 			return err
// 		}
// 		if !info.IsDir() {
// 			relPath, _ := filepath.Rel(path, walkPath)
// 			files = append(files, relPath)
// 		}
// 		return nil
// 	})

// 	return err == nil && len(files) > 0, files
// }
