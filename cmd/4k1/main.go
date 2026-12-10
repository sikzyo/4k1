package main

import (
	"fmt"
	"log"

	"github.com/sikzyo/4k1/internal/dir"
	"github.com/sikzyo/4k1/internal/menu"
	"github.com/sikzyo/4k1/internal/shell"
	"github.com/sikzyo/4k1/internal/steps"
)

var mainMenu = menu.Menu{
	Title: "✦ Menu Principal ✦",
	Logo:  true,
	Options: []menu.Step{
		{Title: "Instalación completa", Function: steps.FullInstall, SuccesText: "✦ Instalación exitosa ✦"},
		{Title: "Instalación por módulos", Function: steps.IndividualInstall},
	},
	Fallback: menu.Step{
		Title:    "Salir de 4k1",
		Function: exitApp,
	},
}

func main() {
	err := dir.Init()
	if err != nil {
		log.Fatal(err)
	}

	err = run()
	if err != nil {
		log.Fatal(err)
	}
}

func run() error {
	for {
		err := menu.ShowMenu(mainMenu)
		if err != nil {
			return err
		}

		response, err := menu.SelectOption(mainMenu.Options, mainMenu.Fallback)
		if err != nil {
			return fmt.Errorf("error al seleccionar una opción: %w", err)
		}

		if response.Exit {
			return nil
		}

		mainMenu.Status = response.Status
	}
}

func exitApp() error {
	err := shell.RunCommand(true, "clear")
	if err != nil {
		return fmt.Errorf("no se puede limpiar la pantalla: %w", err)
	}

	fmt.Println("✦ Gracias por utilizar 4k1 ✦")

	return nil
}
