// Package shell is for executing commands
package shell

import (
	"os"
	"os/exec"
)

func RunCommand(showOutput bool, name string, arg ...string) error {
	cmd := exec.Command(name, arg...)

	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr

	if showOutput {
		cmd.Stdout = os.Stdout
	}

	return cmd.Run()
}
