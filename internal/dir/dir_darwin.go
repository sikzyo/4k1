// Package dir manage user folders
package dir

import (
	"fmt"
	"os"
	"path/filepath"
)

var (
	HomeDir   string
	ConfigDir string
)

func Init() error {
	var err error

	HomeDir, err = os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("no se puede obtener la carpeta home: %w", err)
	}

	ConfigDir = filepath.Join(HomeDir, ".config")

	return nil
}
