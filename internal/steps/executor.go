package steps

import (
	"fmt"

	"github.com/sikzyo/4k1/internal/menu"
	"github.com/sikzyo/4k1/internal/shell"
)

var individualInstallMenu = menu.Menu{
	Title:   "✦ Instalación individual ✦",
	Logo:    false,
	Options: allSteps,
	Fallback: menu.Step{
		Title:    "Regresar al menu principal",
		Function: func() error { return nil },
	},
}

func FullInstall() error {
	for _, currentStep := range allSteps {
		err := shell.RunCommand(true, "clear")
		if err != nil {
			return fmt.Errorf("no se puedo limpiar la pantalla: %v", err)
		}

		fmt.Println("✦", currentStep.Title, "✦")

		err = currentStep.Function()
		if err != nil {
			return fmt.Errorf("ocurrió un error en %s: %v", currentStep.Title, err)
		}
	}
	return nil
}

func IndividualInstall() error {
	for {
		err := menu.ShowMenu(individualInstallMenu)
		if err != nil {
			return fmt.Errorf("no se puede renderizar el menu: %w", err)
		}

		finish, err := menu.SelectOption(individualInstallMenu.Options, individualInstallMenu.Fallback)
		if err != nil {
			return fmt.Errorf("error al seleccionar una opción: %w", err)
		}

		if finish {
			return nil
		}
	}
}
