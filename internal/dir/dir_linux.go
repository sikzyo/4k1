package dir

import (
	"fmt"
	"os"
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

	ConfigDir, err = os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("no se puede obtener la carpeta de configuración: %w", err)
	}

	return nil
}
