/*
Copyright © 2025 AKINOLA ABIODUN E. <akinolaemmanuel49@gmail.com>
*/
package cmd

import (
	"fmt"

	"github.com/akinolaemmanuel49/sketchstack/internal/tui"
	"github.com/spf13/cobra"
)

// initCmd scaffolds a new project
var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a new backend project",
	Run: func(cmd *cobra.Command, args []string) {
		if err := tui.Start(); err != nil {
			fmt.Println("❌ TUI failed:", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(initCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// initCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// initCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
