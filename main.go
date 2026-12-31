// Command monkey runs a Monkey script or starts an interactive session.
package main

import (
	"monkey/repl"
	"monkey/script"
	"os"
)

// main runs the script named by the first argument, or starts the REPL when
// no arguments are supplied.
func main() {
	if len(os.Args) > 1 {
		script.Start()
	} else {
		repl.Start()
	}
}
