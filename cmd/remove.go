package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/akinolaemmanuel49/sketchstack/internal/lifecycle"
	"github.com/akinolaemmanuel49/sketchstack/internal/manifest"
	"github.com/akinolaemmanuel49/sketchstack/internal/registry"
	"github.com/spf13/cobra"
)

var (
	removeDir   string
	removeForce bool
)

var removeCmd = &cobra.Command{
	Use:   "remove <feature>",
	Short: "Remove a feature and its tracked files from a SketchStack project",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		feat := registry.NormalizeFeatureID(args[0])
		if !removeForce {
			m, err := manifest.Read(removeDir)
			if err != nil {
				return err
			}
			deps := registry.DependentFeatures(feat, m.Features)
			if len(deps) > 0 {
				fmt.Printf("Warning: enabled feature(s) [%s] depend on %q.\n", strings.Join(deps, ", "), feat)
			}
			files := m.FeatureFiles[feat]
			if len(files) > 0 {
				fmt.Printf("This will permanently delete %d tracked file(s) for %q.\n", len(files), feat)
			}
			fmt.Print("Proceed with destructive removal? [y/N]: ")
			reader := bufio.NewReader(os.Stdin)
			ans, _ := reader.ReadString('\n')
			ans = strings.ToLower(strings.TrimSpace(ans))
			if ans != "y" && ans != "yes" {
				fmt.Println("Removal cancelled.")
				return nil
			}
			removeForce = true
		}

		rep, err := lifecycle.RemoveFeature(removeDir, feat, lifecycle.RemoveOptions{Force: removeForce})
		if err != nil {
			return err
		}
		for _, w := range rep.Warnings {
			fmt.Println("Warning:", w)
		}
		fmt.Printf("Removed feature %q (%d file(s) deleted, %d base file(s) updated)\n",
			rep.Feature, len(rep.RemovedFiles), len(rep.UpdatedBase))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(removeCmd)
	removeCmd.Flags().StringVar(&removeDir, "dir", ".", "Target project directory")
	removeCmd.Flags().BoolVar(&removeForce, "force", false, "Skip confirmation and force destructive removal")
}
