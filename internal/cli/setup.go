package cli

import (
	"github.com/spf13/cobra"
	"go.mattglei.ch/musicvault/internal/conf"
	"go.mattglei.ch/musicvault/internal/secrets"
	"go.mattglei.ch/timber"
)

var setup = &cobra.Command{
	Use:   "setup",
	Short: "Setup musicvault",
	Run: func(cmd *cobra.Command, args []string) {
		config := conf.Prompt()
		s := secrets.Prompt()

		path := config.Write()
		timber.Done("created config file at", path)
		s.WriteToKeychain()
		timber.Done("wrote secrets to system's keychain")
	},
}

func init() {
	root.AddCommand(setup)
}
