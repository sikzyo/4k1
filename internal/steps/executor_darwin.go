package steps

import "fmt"

var allSteps = []step{
	{name: "Xcode"},
}

func FullInstall() {
	fmt.Println("Probando, esto solo se debe compilar para Mac")
}
