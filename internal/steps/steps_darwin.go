package steps

import "github.com/sikzyo/4k1/internal/menu"

var allSteps = []menu.Step{
	{Title: "Xcode", Function: xcode},
	{Title: "Homebrew", Function: homebrew},
	{Title: "Git", Function: git},
}
