package menu

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/sikzyo/4k1/internal/input"
)

func SelectOption(options []Step, fallback Step) (Response, error) {
	fmt.Println("✦ Selecciona una opción")
	fmt.Print("-> ")

	response, err := input.GetInput()
	if err != nil {
		return Response{}, fmt.Errorf("no se puede obtener la respuesta: %w", err)
	}

	response = strings.TrimSpace(response)
	if response == "" {
		return Response{Exit: false, Status: "△ Debes ingresar una respuesta △"}, nil
	}

	num, err := strconv.Atoi(response)
	if err != nil {
		return Response{Exit: false, Status: "△ Debes ingresar un numero △"}, nil
	}

	if num == 0 {
		return Response{Exit: true}, fallback.Function()
	}

	if num < 1 || num > len(options) {
		return Response{Exit: false, Status: "△ La opción no es valida △"}, nil
	}

	option := options[num-1]
	if err := option.Function(); err != nil {
		return Response{}, fmt.Errorf("error en el paso %d (%s): %w", num, option.Title, err)
	}

	return Response{Status: option.SuccesText}, nil
}
