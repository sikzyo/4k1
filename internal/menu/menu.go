// Package menu utilities to render the menu
package menu

type Menu struct {
	Title    string
	Logo     bool
	Options  []Step
	Status   string
	Fallback Step
}

type Step struct {
	Title      string
	Function   func() error
	SuccesText string
}

type Response struct {
	Exit   bool
	Status string
}
