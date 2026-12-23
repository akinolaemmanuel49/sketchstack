package cmd

import (
	"fmt"

	"github.com/akinolaemmanuel49/sketchstack/internal/lifecycle"
	"github.com/spf13/cobra"
)

var (
	addDir    string
	addDriver string
	addForce  bool
)

var addCmd = &cobra.Command{
	Use:   "add <feature>",
	Short: "Add a feature (auth, user, docker, postgres, mongo) to an existing SketchStack project",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		rep, err := lifecycle.AddFeature(addDir, args[0], lifecycle.AddOptions{
			Driver: addDriver,
			Force:  addForce,
		})
		if err != nil {
			return err
		}
		for _, w := range rep.Warnings {
			fmt.Println("Warning:", w)
		}
		fmt.Printf("Added feature %q (%d file(s) added, %d base file(s) updated)\n",
			rep.Feature, len(rep.AddedFiles), len(rep.UpdatedBase))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
	addCmd.Flags().StringVar(&addDir, "dir", ".", "Target project directory")
	addCmd.Flags().StringVar(&addDriver, "driver", "", "Database driver/ORM when adding postgres or mongo")
	addCmd.Flags().BoolVar(&addForce, "force", false, "Overwrite modified base files")
}
