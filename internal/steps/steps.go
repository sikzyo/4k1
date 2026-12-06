// Package steps is to perform the installation steps in order
package steps

type step struct {
	name     string
	function func() error
}

var (
	userName  string
	userEmail string
)
