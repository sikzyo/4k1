package steps

import "github.com/sikzyo/4k1/internal/menu"

var allSteps = []menu.Step{
	{Title: "Xcode", Function: xcode, SuccesText: "✦ Xcode instalado ✦"},
	{Title: "Homebrew", Function: homebrew, SuccesText: "✦ Homebrew instalado ✦"},
	{Title: "Git", Function: git, SuccesText: "✦ Git instalado ✦"},
}
