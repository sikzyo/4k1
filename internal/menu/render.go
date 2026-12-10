package menu

import (
	"fmt"

	"github.com/sikzyo/4k1/internal/shell"
)

func ShowMenu(currentMenu Menu) error {
	err := shell.RunCommand(true, "clear")
	if err != nil {
		return fmt.Errorf("no se puedo limpiar la pantalla: %w", err)
	}

	if currentMenu.Logo {
		showLogo()
	}
	showDivider()
	fmt.Println(currentMenu.Title)
	showDivider()
	showOptions(currentMenu.Options)
	showDivider()
	fmt.Println("0", "-", currentMenu.Fallback.Title)
	showDivider()

	if currentMenu.Status != "" {
		showStatus(currentMenu.Status)
		showDivider()
	}

	return nil
}

func showLogo() {
	fmt.Println("   __ __  __  ___")
	fmt.Println("  / // / / /_<  /")
	fmt.Println(" / // /_/ //_/ / ")
	fmt.Println("/__  __/ ,< / /  ")
	fmt.Println("  /_/ /_/|_/_/   ")
}

func showDivider() {
	fmt.Println("--------------------")
}

func showOptions(options []Step) {
	for index, option := range options {
		fmt.Println(index+1, "-", option.Title)
	}
}

func showStatus(status string) {
	fmt.Println(status)
}
