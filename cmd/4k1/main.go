package main

import (
	"fmt"
	"log"

	"github.com/sikzyo/4k1/internal/dir"
	"github.com/sikzyo/4k1/internal/input"
	"github.com/sikzyo/4k1/internal/menu"
	"github.com/sikzyo/4k1/internal/steps"
)

var mainMenu = menu.Menu{
	Title: "✦ Menu Principal ✦",
	Logo:  true,
	Options: []menu.MenuOptions{
		{Title: "Instalación completa"},
		{Title: "Instalación por módulos"},
	},
	Fallback: "Salir de 4k1",
}

var status string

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

		if status != "" {
			fmt.Println(status)
			status = ""
		}

		fmt.Println("✦ Selecciona una opción")
		fmt.Print("-> ")

		response, err := input.GetInput()
		if err != nil {
			return fmt.Errorf("no se puedo obtener el error: %v", err)
		}

		switch response {
		case "1":
			err = steps.FullInstall()
			if err != nil {
				return fmt.Errorf("ocurrió un error en la instalación: %v", err)
			}
			status = "✦ Instalación exitosa ✦"
		case "2":
			status = "△ Próximamente... △"
		case "0":
			fmt.Println("✦ Gracias por utilizar 4k1 ✦")
			return nil
		default:
			status = "△ Opción no disponible △"
		}
	}
}
