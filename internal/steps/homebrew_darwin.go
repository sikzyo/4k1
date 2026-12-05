package steps

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/sikzyo/4k1/internal/dir"
	"github.com/sikzyo/4k1/internal/download"
	"github.com/sikzyo/4k1/internal/shell"
)

// TODO: Se debe validar si Homebrew esta instalado
// Se debe instalar Homebrew usando las instrucciones
// Se debe configurar Homebrew
// Se debe de actualizar el path

const homebrewURL = "https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh"

func homebrew() error {
	err := validateHomebrew()
	if err == nil {
		return nil
	}

	err = installHomebrew()
	if err != nil {
		return fmt.Errorf("no se puedo instalar Homebrew: %w", err)
	}

	err = configHomebrew()
	if err != nil {
		return fmt.Errorf("no se puedo descargar el archivo de configuración: %w", err)
	}

	err = updatePath()
	if err != nil {
		return fmt.Errorf("no se pudo actualizar el path: %w", err)
	}

	err = validateHomebrew()
	if err != nil {
		return fmt.Errorf("no se instalo correctamente Homebrew: %w", err)
	}

	return nil
}

func validateHomebrew() error {
	err := shell.RunCommand(false, "brew", "--version")
	if err != nil {
		return err
	}
	return nil
}

func installHomebrew() error {
	tempDir, err := os.MkdirTemp("", "homebrew-installation-*")
	if err != nil {
		return fmt.Errorf("error al crear carpeta temporal: %w", err)
	}
	defer os.RemoveAll(tempDir)

	scriptPath := filepath.Join(tempDir, "install.sh")

	err = download.DownloadFile(scriptPath, homebrewURL)
	if err != nil {
		return fmt.Errorf("error al descargar el instalador: %w", err)
	}

	err = shell.RunCommand(true, "/bin/bash", scriptPath)
	if err != nil {
		return fmt.Errorf("no se puede ejecutar el instalador: %w", err)
	}

	return nil
}

func configHomebrew() error {
	configFile := filepath.Join(dir.HomeDir, ".zprofile")
	downloadURL, err := download.SetDownloadURL(".zprofile")
	if err != nil {
		return fmt.Errorf("no se puede generar la URL de descarga: %w", err)
	}

	err = download.DownloadFile(configFile, downloadURL)
	if err != nil {
		return fmt.Errorf("se presento un error al descargar .zprofile: %w", err)
	}

	return nil
}

func updatePath() error {
	err := os.Setenv("PATH", "/opt/homebrew/bin:"+os.Getenv("PATH"))
	if err != nil {
		return fmt.Errorf("no se puede asignar brew al path: %w", err)
	}

	return nil
}
