// Package repl provides the interactive Monkey read-eval-print loop.
package repl

import (
	"bufio"
	"fmt"
	"io"
	"monkey/evaluator"
	"monkey/object"
	"os"
	"os/user"
	"strings"
)

// Start greets the user and runs an interactive Monkey session in the current
// working directory. It reads from standard input and writes prompts and results
// to standard output and diagnostics to standard error.
func Start() {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot determine the current directory: %v\n", err)
		return
	}
	name := "there"
	if currentUser, err := user.Current(); err == nil {
		name = currentUser.Username
	}

	fmt.Printf(
		"Hello %s! This is the Monkey %s programming language!\n",
		name,
		evaluator.VERSION.Value,
	)

	fmt.Println("Feel free to type in commands.")

	run(os.Stdin, os.Stdout, os.Stderr, cwd)
}

// run reads a REPL session into one persistent environment. It waits for more
// input when the parser reports an incomplete submission, and reports any
// remaining diagnostic at EOF. The cwd is exposed to Monkey as DIR.
func run(in io.Reader, out, errOut io.Writer, cwd string) {
	env := object.NewEnvironment()
	scanner := bufio.NewScanner(in)
	var source strings.Builder
	var pending *object.Error

	for {
		if pending != nil {
			fmt.Fprint(out, ".. ")
		} else {
			fmt.Fprint(out, ">> ")
		}
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Fprintf(errOut, "cannot read REPL input: %v\n", err)
			} else if pending != nil {
				fmt.Fprintln(errOut, pending.Inspect())
			}
			return
		}
		if source.Len() > 0 {
			source.WriteByte('\n')
		}
		source.WriteString(scanner.Text())
		result := evaluator.Run(source.String(), "__REPL__", cwd, true, env)
		evalErr, raised := object.AsRaisedError(result)
		if raised && evalErr.NeedsMoreInput() {
			pending = evalErr
			continue
		}
		pending = nil
		source.Reset()
		if raised {
			fmt.Fprintln(errOut, evalErr.Inspect())
		} else if result != nil {
			fmt.Fprintln(out, result.Inspect())
		}
	}
}
