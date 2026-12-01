// Package input is for capturing user input
package input

import (
	"bufio"
	"io"
	"os"
)

var scan = bufio.NewScanner(os.Stdin)

func GetInput() (string, error) {
	if scan.Scan() {
		return scan.Text(), nil
	}

	err := scan.Err()
	if err != nil {
		return "", err
	}

	return "", io.EOF
}
