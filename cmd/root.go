/*
Copyright © 2025 AKINOLA ABIODUN E. <akinolaemmanuel49@gmail.com>
*/
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "sketchstack",
	Short: "SketchStack scaffolds modular backend projects across Go, Python, and TypeScript.",
	Long: `SketchStack is a multi-language CLI and Web UI tool for scaffolding
production-ready backend projects with pluggable auth, user CRUD, databases, and Docker.`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
