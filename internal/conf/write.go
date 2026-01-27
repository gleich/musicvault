package conf

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"
	"go.mattglei.ch/timber"
)

func (c Config) Write() string {
	path := path()

	bin, err := toml.Marshal(c)
	if err != nil {
		timber.Fatal(err, "failed to marshal config into toml")
	}

	dir := filepath.Dir(path)
	err = os.MkdirAll(dir, 0755)
	if err != nil {
		timber.Fatal(err, "failed to make parent directory")
	}

	_, err = os.Stat(path)
	if !errors.Is(err, fs.ErrNotExist) {
		err = os.Remove(path)
		if err != nil {
			timber.Fatal(err, "failed to remove existing config file")
		}
	}

	err = os.WriteFile(path, bin, 0644)
	if err != nil {
		timber.Fatal(err, "failed to write toml data to config file")
	}

	return path
}
