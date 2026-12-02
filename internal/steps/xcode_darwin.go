package steps

import (
	"fmt"
	"time"

	"github.com/sikzyo/4k1/internal/shell"
)

func xcode() error {
	err := validateXcode()
	if err == nil {
		return nil
	}

	err = installXcode()
	if err != nil {
		return err
	}

	err = validateXcode()
	if err != nil {
		return err
	}

	return nil
}

func validateXcode() error {
	err := shell.RunCommand(false, "xcode-select", "-p")
	if err != nil {
		return fmt.Errorf("error al validar xcode: %v", err)
	}
	return nil
}

func installXcode() error {
	fmt.Println("-> Se abrió una ventana para realizar la instalación de Xcode")
	fmt.Println("-> Realice la instalación mediante esta ventana")
	fmt.Println("-> Una vez terminado puedes regresar a para continuar")

	err := shell.RunCommand(true, "xcode-select", "--install")
	if err != nil {
		return fmt.Errorf("error al instalar Xcode: %v", err)
	}

	for {
		time.Sleep(3 * time.Second)
		cmd := shell.RunCommand(false, "pgrep", "-x", "Install Command Line Developer Tools")
		if cmd != nil {
			return nil
		}
	}
}
