package conf

import (
	"errors"
	"io/fs"
	"os"

	"github.com/pelletier/go-toml/v2"
	"go.mattglei.ch/timber"
)

func Read() Config {
	path := path()
	bin, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			timber.ErrorMsg("config file doesn't exist. please run `musicvault setup`")
			os.Exit(1)
		}
		timber.Fatal(err, "failed to read from config file from", path)
	}

	var data Config
	err = toml.Unmarshal(bin, &data)
	if err != nil {
		timber.Fatal(err, "failed to unmarshal toml data")
	}
	return data
}
