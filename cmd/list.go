package cmd

import (
	"fmt"
	"strings"

	"github.com/akinolaemmanuel49/sketchstack/internal/registry"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List supported languages, frameworks, database drivers, and features",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Supported Languages & Frameworks:")
		for _, lang := range registry.AllLanguages() {
			fmt.Printf("\n  %s (%s) - %s\n", lang.Name, lang.ID, lang.Description)
			for _, fw := range lang.Frameworks {
				var pgDrivers, mgDrivers []string
				for _, d := range fw.Drivers {
					if d.Database == registry.DBPostgres {
						pgDrivers = append(pgDrivers, d.ID)
					} else if d.Database == registry.DBMongo {
						mgDrivers = append(mgDrivers, d.ID)
					}
				}
				fmt.Printf("    - %-12s %-10s %s\n", fw.Name, "("+fw.ID+")", fw.Description)
				if len(pgDrivers) > 0 {
					fmt.Printf("        postgres: %s\n", strings.Join(pgDrivers, ", "))
				}
				if len(mgDrivers) > 0 {
					fmt.Printf("        mongo:    %s\n", strings.Join(mgDrivers, ", "))
				}
				if len(fw.Options) > 0 {
					var opts []string
					for _, o := range fw.Options {
						opts = append(opts, o.ID)
					}
					fmt.Printf("        options:  %s\n", strings.Join(opts, ", "))
				}
			}
		}

		fmt.Println("\nAvailable Features:")
		for _, f := range registry.AllFeatures() {
			deps := ""
			if len(f.DependsOn) > 0 {
				deps = fmt.Sprintf(" [depends on: %s]", strings.Join(f.DependsOn, ", "))
			}
			fmt.Printf("  - %-8s (%s)%s\n", f.ID, f.Description, deps)
		}
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
