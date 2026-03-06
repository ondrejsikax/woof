package root

import (
	"github.com/ondrejsikax/woof/version"
	"github.com/sikalabs/dogsay/pkg/dogsay"
	"github.com/spf13/cobra"
)

var Cmd = &cobra.Command{
	Use:   "woof",
	Short: "woof, " + version.Version,
	Run: func(cmd *cobra.Command, args []string) {
		dogsay.PrintDogSay("Woof!")
	},
}
