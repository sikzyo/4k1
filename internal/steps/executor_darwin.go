package steps

import (
	"fmt"

	"github.com/sikzyo/4k1/internal/shell"
)

var allSteps = []step{
	{name: "Xcode", function: xcode},
}

func FullInstall() error {
	for _, currentStep := range allSteps {
		err := shell.RunCommand(true, "clear")
		if err != nil {
			return fmt.Errorf("no se puedo limpiar la pantalla: %v", err)
		}

		fmt.Println("✦", currentStep.name, "✦")

		err = currentStep.function()
		if err != nil {
			return fmt.Errorf("ocurrio un error en %s: %v", currentStep.name, err)
		}
	}
	return nil
}
