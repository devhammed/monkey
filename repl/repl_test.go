package repl

import (
	"bytes"
	"strings"
	"testing"
)

// TestMultilineTryAndErrorRecovery checks continuation prompts, evaluation of a
// multiline try statement, and continued evaluation after a runtime error.
func TestMultilineTryAndErrorRecovery(t *testing.T) {
	const input = "try {\n  throw error(\"boom\")\n} catch (e) {\n  e.line\n} finally {\n  99\n}\nmissing\n42\n"
	var out, errOut bytes.Buffer
	run(strings.NewReader(input), &out, &errOut, t.TempDir())
	if !strings.Contains(out.String(), ".. 2\n") || !strings.Contains(out.String(), ">> 42\n") {
		t.Fatalf("unexpected output: %q", out.String())
	}
	if got := errOut.String(); got != "__REPL__:1:1: RuntimeError: identifier not found: missing\n" {
		t.Fatalf("unexpected errors: %q", got)
	}
}

// TestCaughtErrorIsPrintedAsAValue checks that returning a caught error prints
// it to the output stream rather than the diagnostic stream.
func TestCaughtErrorIsPrintedAsAValue(t *testing.T) {
	var out, errOut bytes.Buffer
	run(strings.NewReader("try { throw error(\"boom\") } catch (err) { err }\n"), &out, &errOut, t.TempDir())
	if !strings.Contains(out.String(), "RuntimeError: boom\n") || errOut.Len() != 0 {
		t.Fatalf("caught error should go to stdout: stdout=%q stderr=%q", out.String(), errOut.String())
	}
}

// TestIncompleteInputAtEOF checks that ending input before closing a try block
// reports a syntax diagnostic.
func TestIncompleteInputAtEOF(t *testing.T) {
	var out, errOut bytes.Buffer
	run(strings.NewReader("try {\n  1\n"), &out, &errOut, t.TempDir())
	if got := errOut.String(); !strings.Contains(got, "__REPL__:2:4: SyntaxError: expected '}'") {
		t.Fatalf("missing incomplete-input diagnostic: %q", got)
	}
}
