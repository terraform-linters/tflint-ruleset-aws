package genutils

import (
	"fmt"
	"os"
)

// Main is the main function of a generator. It prints an error and exits.
func Main(generate func() error) {
	if err := generate(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(1)
	}
}
