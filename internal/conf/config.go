package conf

import (
	"os"
	"path/filepath"

	"go.mattglei.ch/timber"
)

type Config struct {
	Folder string `toml:"folder"`
}

func path() string {
	home, err := os.UserHomeDir()
	if err != nil {
		timber.Fatal(err, "failed to get user's home directory")
	}

	return filepath.Join(home, ".config", "musicvault", "config.toml")
}
