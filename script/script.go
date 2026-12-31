package script

import (
	"fmt"
	"monkey/evaluator"
	"monkey/object"
	"os"
	"path/filepath"
)

// Start runs the script file passed
func Start() {
	file := os.Args[1]
	abs, err := filepath.Abs(file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot resolve script path %q: %v\n", file, err)
		os.Exit(1)
	}

	data, err := os.ReadFile(abs)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot read script %q: %v\n", abs, err)
		os.Exit(1)
	}

	env := object.NewEnvironment()
	evaluated := evaluator.Run(string(data), abs, filepath.Dir(abs), true, env)

	if failure, ok := object.AsRaisedError(evaluated); ok {
		fmt.Fprintln(os.Stderr, failure.Inspect())
		os.Exit(1)
	}
}
