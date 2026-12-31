package evaluator

import (
	"fmt"
	"monkey/object"
	"monkey/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLocatedFailures checks the kind, message, and source location of lexical,
// syntax, and runtime errors.
func TestLocatedFailures(t *testing.T) {
	for _, tc := range []struct {
		name, source, message string
		kind                  object.ErrorKind
		line, col             int
	}{
		{"illegal character", "# comment\r\n  @", `unexpected character "@"`, object.LexicalError, 2, 3},
		{"unterminated string", "x = \"broken\\", "unterminated string literal", object.LexicalError, 1, 5},
		{"unknown escape", `x = "\q"`, `unsupported escape sequence \q`, object.LexicalError, 1, 5},
		{"syntax", "fn(42) {}", "expected an identifier", object.SyntaxError, 1, 4},
		{"incomplete block", "try {\n  1", "expected '}'", object.SyntaxError, 2, 4},
		{"missing handler", "try {}", "expected 'catch' or 'finally'", object.SyntaxError, 1, 7},
		{"malformed exponent", "1e+", "invalid or out-of-range floating-point literal", object.SyntaxError, 1, 1},
		{"identifier", "x = 1\n  missing", "identifier not found: missing", object.RuntimeError, 2, 3},
		{"arithmetic", "1 / 0.0", "division by zero", object.RuntimeError, 1, 3},
		{"builtin", "len()", "len: expected exactly", object.RuntimeError, 1, 4},
		{"selector", `1.bad`, "index operator not supported", object.RuntimeError, 1, 2},
		{"unicode column", `"é😀" + false`, "type mismatch", object.RuntimeError, 1, 6},
		{"nested origin", "len([1, missing])", "identifier not found: missing", object.RuntimeError, 1, 9},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := Run(tc.source, "test.monkey", "", true, object.NewEnvironment())
			failure, ok := result.(*object.Error)
			if !ok {
				t.Fatalf("expected error, got %T (%v)", result, result)
			}
			want := token.Position{File: "test.monkey", Line: tc.line, Column: tc.col}
			if failure.Position != want || failure.Kind != tc.kind || !strings.Contains(failure.Message, tc.message) {
				t.Fatalf("got %s; want %s: %s: %s", failure.Inspect(), want, tc.kind, tc.message)
			}
			if !strings.HasPrefix(failure.Inspect(), want.String()+": ") {
				t.Fatalf("missing location prefix: %s", failure.Inspect())
			}
		})
	}
}

// TestTryCatchFinally covers catch binding scope and error propagation, and
// checks how finally interacts with normal results, returns, and raised errors.
func TestTryCatchFinally(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		want         string
	}{
		{"success skips catch", `a = [0]
		try { a[0] = 1 } catch { a[0] = 99 } finally { a[0] = a[0] + 2 }
		a[0]`, "3"},
		{"return runs finally", `a = [0]
		f = fn() { try { return 5 } finally { a[0] = 7 } }
		[f(), a[0]]`, "[5, 7]"},
		{"catch return runs finally", `a = [0]
		f = fn() { try { throw error("boom") } catch { return 5 } finally { a[0] = 7 } }
		[f(), a[0]]`, "[5, 7]"},
		{"nested function can return from finally", `a = [0]
		f = fn() {
		    try { return 5 } finally {
		        cleanup = fn() { return 7 }
		        a[0] = cleanup()
		    }
		}
		[f(), a[0]]`, "[5, 7]"},
		{"return inside expression", `f = fn() { try { x = if (true) { return 5 } } finally {} }
		f()`, "5"},
		{"finally throws", `try { try { throw error("old") } finally { throw error("new") } } catch (e) { e.message }`, "new"},
		{"finally runs after catch error", `a = [0]
		try {
		    try { throw error("old") } catch { throw error("new") } finally { a[0] = 7 }
		} catch (e) { [e.message, a[0]] }`, "[new, 7]"},
		{"catch scopes only binding", `e = "outer"
		try { throw error("inner") } catch (e) {
		    saved = e
		    e = "changed"
		}
		[saved.message, e]`, "[inner, outer]"},
		{"binding shadows builtins", `try { throw error("boom") } catch (len) { len.message }`, "boom"},
		{"error metadata", "try {\n  throw error(\"boom\")\n} catch (e) { [e.kind, e.message, e.file, e.line, e.column] }", "[RuntimeError, boom, test.monkey, 2, 3]"},
		{"map callback propagation", `try { array_map([1], fn(x) { throw error("map") }) } catch (e) { e.message }`, "map"},
		{"each callback propagation", `try { array_each([1], fn(x) { throw error("each") }) } catch (e) { e.message }`, "each"},
		{"reduce callback propagation", `try { array_reduce([1], fn(acc, x) { throw error("reduce") }, 0) } catch (e) { e.message }`, "reduce"},
		{"empty function is null", `type(fn() {}())`, "NULL"},
		{"finally keeps normal result", `try { 42 } finally { 99 }`, "42"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := Run(tc.source, "test.monkey", "", true, object.NewEnvironment())
			if result == nil || result.Inspect() != tc.want {
				t.Fatalf("got %v; want %q", result, tc.want)
			}
		})
	}
}

// TestErrorConstructorReturnsAnOrdinaryValue checks that error creates data
// with an inspectable kind and message without triggering catch.
func TestErrorConstructorReturnsAnOrdinaryValue(t *testing.T) {
	const source = `
pending = null
try {
    pending = error("invalid port", "ValidationError")
} catch { throw error("constructor raised an error") }
[type(pending), pending.kind, pending.message, error("default").kind]`
	result := Run(source, "test.monkey", "", true, object.NewEnvironment())
	if result == nil || result.Inspect() != "[ERROR, ValidationError, invalid port, RuntimeError]" {
		t.Fatalf("expected ordinary ERROR data, got %v", result)
	}
}

// TestThrowSetsLocationForCustomError checks that a caught custom error records
// the throw site without changing the original error value.
func TestThrowSetsLocationForCustomError(t *testing.T) {
	const source = "saved = error(\"invalid port\", \"ValidationError\")\ntry {\n  throw saved\n} catch (err) { err }"
	env := object.NewEnvironment()
	result := Run(source, "test.monkey", "", true, env)
	caught, ok := result.(*object.Error)
	if want := "test.monkey:3:3: ValidationError: invalid port"; !ok || caught.Inspect() != want {
		t.Fatalf("expected %q, got %v", want, result)
	}
	if _, raised := object.AsRaisedError(caught); raised {
		t.Fatal("caught error is still raised")
	}
	if saved, ok := env.Get("saved"); !ok || saved.Value.(*object.Error).Position.Line != 0 {
		t.Fatal("throw modified the original unraised value")
	}
}

// TestThrowRejectsNonErrors checks that throwing non-error values raises a
// runtime error identifying the operand type and throw site.
func TestThrowRejectsNonErrors(t *testing.T) {
	for _, tc := range []struct{ value, kind string }{
		{`"boom"`, "STRING"}, {`42`, "INTEGER"}, {`null`, "NULL"}, {`{}`, "HASH"},
	} {
		source := "try {\n  throw " + tc.value + "\n} catch (err) { err }"
		result := Run(source, "test.monkey", "", true, object.NewEnvironment())
		err, ok := result.(*object.Error)
		want := "test.monkey:2:3: RuntimeError: throw: expected an ERROR, got " + tc.kind
		if !ok || !strings.HasPrefix(err.Inspect(), want) {
			t.Errorf("expected %q for %s, got %v", want, tc.value, result)
		}
	}
}

// TestErrorConstructorValidatesArguments checks that error rejects non-string
// arguments and a blank kind.
func TestErrorConstructorValidatesArguments(t *testing.T) {
	for _, tc := range []struct{ call, want string }{
		{`error(1)`, "error: expected argument #1 to be `STRING`"},
		{`error("message", 2)`, "error: expected argument #2 to be `STRING`"},
		{`error("message", " ")`, "error: kind must not be empty"},
	} {
		checkCaughtBuiltinError(t, object.NewEnvironment(), "", tc.call, tc.want)
	}
}

// TestSavedErrorEqualitySurvivesThrowAndCatch checks that rethrowing and catching
// an error preserves its identity and keeps it distinct from an equal-message error.
func TestSavedErrorEqualitySurvivesThrowAndCatch(t *testing.T) {
	const source = `
saved = error("not found")
other = error("not found")
fail = fn() { throw saved }
try {
    try { fail() } catch (err) {
        if (err != saved) { throw error("error identity changed") }
        throw err
    }
} catch (err) {
    [err == saved, err != saved, err == other, err != other, saved == saved, err == null]
}`
	result := Run(source, "test.monkey", "", true, object.NewEnvironment())
	if result == nil || result.Inspect() != "[true, false, false, true, true, false]" {
		t.Fatalf("expected stable error identity, got %v", result)
	}
}

// TestCatchUsesErrorAsAnOrdinaryValue checks that a caught error can be returned,
// stored, or explicitly rethrown without propagating automatically as a failure.
func TestCatchUsesErrorAsAnOrdinaryValue(t *testing.T) {
	const source = `
make_error = fn() { try { throw error("boom") } catch (err) { return err } }
saved = make_error()
try { throw saved } catch (err) { reraised = err.message }
try { saved } catch { throw error("caught value propagated") }
values = array_map([1], fn(x) { saved })
[type(saved), values[0].message, reraised, saved.message]`
	result := Run(source, "test.monkey", "", true, object.NewEnvironment())
	if result == nil || result.Inspect() != "[ERROR, boom, boom, boom]" {
		t.Fatalf("expected an ordinary ERROR value, got %v", result)
	}

	result = Run(`try { throw error("boom") } catch (err) { err }`, "test.monkey", "", true, object.NewEnvironment())
	caught, ok := result.(*object.Error)
	if !ok || caught.Message != "boom" {
		t.Fatalf("expected the caught Error object, got %v", result)
	}
	if _, raised := object.AsRaisedError(result); raised {
		t.Fatal("caught Error result is still raised")
	}
}

// TestParseReportsIndependentFailuresWithoutExecuting checks that a syntax error
// and a separate lexical error are both reported without running the program.
func TestParseReportsIndependentFailuresWithoutExecuting(t *testing.T) {
	env := object.NewEnvironment()
	result := Run("x = 1\nfn(42) {}\n@", "test.monkey", "", true, env)
	failure, ok := result.(*object.Error)
	if !ok || failure.Kind != object.SyntaxError || len(failure.Additional) != 1 || failure.Additional[0].Kind != object.LexicalError {
		t.Fatalf("expected one syntax and one lexical diagnostic, got %v", result)
	}
	if _, ok := env.Get("x"); ok {
		t.Fatal("program ran despite parse errors")
	}
}

// TestFinallyRunsBeforeUncaughtError checks that cleanup takes effect before
// the original uncaught error is returned.
func TestFinallyRunsBeforeUncaughtError(t *testing.T) {
	env := object.NewEnvironment()
	result := Run(`try { throw error("boom") } finally { cleaned = true }`, "test.monkey", "", true, env)
	failure, ok := result.(*object.Error)
	if !ok || failure.Message != "boom" {
		t.Fatalf("expected original error, got %v", result)
	}
	if value, ok := env.Get("cleaned"); !ok || value.Value.Inspect() != "true" {
		t.Fatal("finally did not run")
	}
}

// TestCallFrameNames checks how arity errors and traces name aliases, selectors,
// builtin callbacks, and anonymous calls.
func TestCallFrameNames(t *testing.T) {
	for _, tc := range []struct{ setup, call, name string }{
		{"work = fn(x) { x }\nalias = work", `alias()`, "alias"},
		{`api = {"inner": {"work": fn(x) { x }}}`, `api.inner.work()`, "api.inner.work"},
		{"", `array_map([1], fn(x, y, z) { x })`, "array_map callback"},
	} {
		checkCaughtBuiltinError(t, object.NewEnvironment(), tc.setup, tc.call, tc.name+": expected at least")
	}

	for _, tc := range []struct{ source, want string }{
		{`api = {"work": fn() { throw error("boom") }}` + "\napi.work()", "called from test.monkey:2:9 (api.work)"},
		{`fn() { throw error("boom") }()`, "(anonymous)"},
	} {
		result := Run(tc.source, "test.monkey", "", true, object.NewEnvironment())
		failure, ok := object.AsRaisedError(result)
		if !ok || !strings.Contains(failure.Inspect(), tc.want) {
			t.Errorf("expected trace containing %q, got %v", tc.want, result)
		}
	}
}

// TestRethrowKeepsPositionAndCallers checks that rethrowing preserves the
// original throw position and caller trace.
func TestRethrowKeepsPositionAndCallers(t *testing.T) {
	const source = "f = fn() {\n  throw error(\"boom\")\n}\ntry { f() } catch (e) { throw e } finally {}"
	result := Run(source, "test.monkey", "", true, object.NewEnvironment())
	failure, ok := result.(*object.Error)
	if !ok {
		t.Fatalf("expected uncaught error, got %T", result)
	}
	want := "test.monkey:2:3: RuntimeError: boom\n  called from test.monkey:4:8 (f)"
	if failure.Inspect() != want {
		t.Fatalf("got %q; want %q", failure.Inspect(), want)
	}
}

// TestErrorDetails exposes additional diagnostics and call frames as independent snapshots.
func TestErrorDetails(t *testing.T) {
	dir := t.TempDir()
	file := writeModule(t, dir, "invalid.monkey", "@\n  $")
	source := fmt.Sprintf(`load = fn() { require(%q) }
try { load() } catch (err) {
    details = err.additional
    details[0].message = "changed"
    frames = err.trace
    frames[0].name = "changed"
    [len(err.additional), err.additional[0].kind, err.additional[0].message,
     err.additional[0].file, err.additional[0].line, err.additional[0].column,
     len(err.trace), err.trace[0].name, err.trace[0].file, err.trace[0].line,
     err.trace[0].column, err.trace[1].name, err.trace[1].line]
}`, file)
	result := Run(source, "main.monkey", dir, true, object.NewEnvironment())
	want := fmt.Sprintf(`[1, LexicalError, unexpected character "$", %s, 2, 3, 2, require, main.monkey, 1, 22, load, 2]`, file)
	if result == nil || result.Inspect() != want {
		t.Fatalf("expected %q, got %v", want, result)
	}

	result = Run(`err = error("not raised")
[len(err.additional), len(err.trace)]`, "main.monkey", dir, true, object.NewEnvironment())
	if result == nil || result.Inspect() != "[0, 0]" {
		t.Fatalf("expected empty arrays, got %v", result)
	}
}

// TestRequirePreservesModuleDiagnostics checks that lexical, syntax, and runtime
// errors retain their kind and location in the required module.
func TestRequirePreservesModuleDiagnostics(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "module.monkey")
	for _, tc := range []struct {
		source string
		kind   object.ErrorKind
	}{
		{"# module\n  @", object.LexicalError},
		{"# module\n  fn(1) {}", object.SyntaxError},
		{"# module\n  missing", object.RuntimeError},
	} {
		if err := os.WriteFile(file, []byte(tc.source), 0600); err != nil {
			t.Fatal(err)
		}
		result := Run(fmt.Sprintf("require(%q)", file), "main.monkey", dir, true, object.NewEnvironment())
		failure, ok := result.(*object.Error)
		if !ok || failure.Kind != tc.kind || failure.Position.File != file || failure.Position.Line != 2 {
			t.Fatalf("expected located %s from required file, got %v", tc.kind, result)
		}
		if !strings.Contains(failure.Inspect(), "called from main.monkey:1:8 (require)") {
			t.Fatalf("missing require call site: %s", failure.Inspect())
		}
		caught := Run(fmt.Sprintf("try { require(%q) } catch (e) { e.file }", file), "main.monkey", dir, true, object.NewEnvironment())
		if caught == nil || caught.Inspect() != file {
			t.Fatalf("expected caught error with module path, got %v", caught)
		}
	}
}
