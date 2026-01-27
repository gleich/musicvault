package cli

import (
	"github.com/spf13/cobra"
	"go.mattglei.ch/timber"
)

var root = &cobra.Command{
	Use:   "musicvault",
	Short: "CLI for backup up your Apple Music Library",
	Run: func(cmd *cobra.Command, args []string) {
		err := cmd.Help()
		if err != nil {
			timber.Fatal(err, "output help")
		}
	},
}

func Execute() {
	root.Execute() // nolint:errcheck
}
