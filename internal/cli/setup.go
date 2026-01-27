package cli

import (
	"github.com/spf13/cobra"
	"go.mattglei.ch/musicvault/internal/conf"
	"go.mattglei.ch/timber"
)

var setup = &cobra.Command{
	Use:   "setup",
	Short: "Setup musicvault",
	Run: func(cmd *cobra.Command, args []string) {
		config := conf.Prompt()
		path := config.Write()
		timber.Done("created config file at", path)
	},
}

func init() {
	root.AddCommand(setup)
}
