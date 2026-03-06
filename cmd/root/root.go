package root

import (
	"fmt"

	"github.com/ondrejsikax/woof/version"
	"github.com/spf13/cobra"
)

var Cmd = &cobra.Command{
	Use:   "woof",
	Short: "woof, " + version.Version,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Woof!")
	},
}
