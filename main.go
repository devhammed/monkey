// Command monkey runs a Monkey script or starts an interactive session.
package main

import (
	"monkey/repl"
	"monkey/script"
	"os"
)

func main() {
	if len(os.Args) > 1 {
		script.Start()
	} else {
		repl.Start()
	}
}
