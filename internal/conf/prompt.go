package conf

import (
	"os"

	"github.com/charmbracelet/huh"
	"go.mattglei.ch/musicvault/internal/prompt"
	"go.mattglei.ch/timber"
)

func Prompt() Config {
	var config Config

	err := huh.NewInput().
		Title("What folder should the backup be made to?").
		Value(&config.Folder).
		Validate(func(s string) error {
			_, err := os.Stat(s)
			return err
		}).
		WithTheme(prompt.Theme).
		Run()
	if err != nil {
		timber.Fatal(err, "failed to ask user for folder")
	}

	return config
}
