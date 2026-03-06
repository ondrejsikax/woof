package cmd

import (
	"github.com/ondrejsikax/woof/cmd/root"
	_ "github.com/ondrejsikax/woof/cmd/version"
	"github.com/spf13/cobra"
)

func Execute() {
	cobra.CheckErr(root.Cmd.Execute())
}
