package evaluator

import (
	"errors"
	"fmt"
	"monkey/object"
	"monkey/token"
	"path/filepath"
	"strings"
	"testing"
)

// TestEveryBuiltinRaisesCatchableArgumentErrors checks that an invalid call to
// each builtin function raises a catchable error naming the builtin.
func TestEveryBuiltinRaisesCatchableArgumentErrors(t *testing.T) {
	for name, value := range builtins {
		if !isCallable(value) {
			continue
		}
		t.Run(name, func(t *testing.T) {
			call := name + "()"
			if name == "input" { // input() is valid and would block on stdin.
				call = "input(42)"
			}
			caught := checkCaughtBuiltinError(t, object.NewEnvironment(), "", call, name+": ")
			if !strings.HasPrefix(caught.Message, name+": ") {
				t.Fatalf("expected a function-prefixed error, got %q", caught.Message)
			}
		})
	}
}

// TestCallingNonFunctionValues verifies that values resolve normally but cannot be called.
func TestCallingNonFunctionValues(t *testing.T) {
	for _, tc := range []struct {
		name, setup, call, message string
	}{
		{"version", "", "VERSION()", "VERSION: not callable (got STRING)"},
		{"stream", "", "STDOUT()", "STDOUT: not callable (got RESOURCE)"},
		{"shadowed function", "len = 42", "len()", "len: not callable (got INTEGER)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkCaughtBuiltinError(t, object.NewEnvironment(), tc.setup, tc.call, tc.message)
		})
	}
}

// TestBuiltinRuntimeFailuresAreCatchable covers failures from I/O, module loading,
// JSON operations, cyclic values, invalid range steps, and callbacks.
func TestBuiltinRuntimeFailuresAreCatchable(t *testing.T) {
	missing := fmt.Sprintf("%q", filepath.Join(t.TempDir(), "missing.monkey"))
	for _, tc := range []struct {
		name, setup, call, message string
	}{
		{"negative read", "", "read(STDIN, -1)", "read: length must not be negative"},
		{"negative write", "", `write(TARGET, "test", -1)`, "write: length must not be negative"},
		{"file open", "", "open(" + missing + ")", "open:"},
		{"missing module", "", "require(" + missing + ")", "require: failed to read file"},
		{"invalid seek", "", "seek(STDIN, 0, 100)", "seek: invalid whence 100"},
		{"host read failure", "", "read(TARGET, 1)", "read: simulated I/O failure"},
		{"host write failure", "", `write(TARGET, "test")`, "write: simulated I/O failure"},
		{"host seek failure", "", "seek(TARGET, 0)", "seek: simulated I/O failure"},
		{"host close failure", "", "close(TARGET)", "close: simulated I/O failure"},
		{"host input failure", "", "input()", "input: simulated I/O failure"},
		{"host print failure", "", `print("test")`, "print: simulated I/O failure"},
		{"bad JSON", "", `json_decode("{broken")`, "json_decode:"},
		{"unsupported JSON value", "", `json_encode(TARGET)`, "unsupported object type RESOURCE"},
		{"cyclic JSON", `a = [null]
		h = {"items": a}
		a[0] = h`, `json_encode(a)`, "json_encode: cyclic reference"},
		{"cyclic print", "a = [null]\na[0] = a", `print(a)`, "print: cyclic reference"},
		{"zero range step", "", "range(0, 10, 0)", "step must be positive"},
		{"array callback builtin failure", "", "array_each([1], len)", "len: expected exactly"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := object.NewEnvironment()
			resource := &object.Resource{Kind: "TEST", Handle: failingBuiltinResource{}}
			for _, name := range []string{"STDIN", "STDOUT", "TARGET"} {
				env.Set(name, resource)
			}
			checkCaughtBuiltinError(t, env, tc.setup, tc.call, tc.message)
		})
	}
}

// TestJSONDecodeReportsPayloadAndCallSiteLocations checks that decoding errors
// identify both the position in the JSON payload and the Monkey call site.
func TestJSONDecodeReportsPayloadAndCallSiteLocations(t *testing.T) {
	for _, tc := range []struct {
		name, payload, message string
	}{
		{"syntax", "{\n  \"port\": }\n}", "JSON line 2, column 11: invalid character"},
		{"bad scalar after other values", "{\n  \"port\": 8080,\n  \"enabled\": truX\n}", "JSON line 3, column 17: invalid character"},
		{"missing comma", "[1\n  2]", "JSON line 2, column 3: invalid character"},
		{"unicode and CRLF", "{\r\n  \"café😊\": @\r\n}", "JSON line 2, column 12: invalid character"},
		{"truncated", "[\n  1,", "JSON line 2, column 5: unexpected end of JSON input"},
		{"blank", " \n", "JSON line 2, column 1: unexpected end of JSON input"},
		{"trailing value", "true\n  [1]", "JSON line 2, column 3: invalid trailing data"},
		{"trailing junk", "{}\r\n \\", "JSON line 2, column 2: invalid trailing data"},
		{"out-of-range number", "[\n  \"1e5000\",\n  1e5000\n]", `JSON line 3, column 3: JSON number "1e5000" is out of range`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := object.NewEnvironment()
			env.Set("payload", &object.String{Value: tc.payload})
			checkCaughtBuiltinError(t, env, "", "json_decode(payload)", tc.message)
		})
	}
}

// TestJSONDecodeDepth checks the default and explicit JSON nesting limits and
// rejects invalid depth arguments.
func TestJSONDecodeDepth(t *testing.T) {
	for _, tc := range []struct {
		name, payload, args, message string
	}{
		{"default allows 512 containers", strings.Repeat("[", 512) + "null" + strings.Repeat("]", 512), "", ""},
		{"default rejects deeper input", strings.Repeat("[", 513) + "null" + strings.Repeat("]", 513), "", "JSON line 1, column 513: exceeded maximum JSON nesting depth of 512"},
		{"explicit depth above default", strings.Repeat("[", 513) + "null" + strings.Repeat("]", 513), ", 513", ""},
		{"explicit depth allows one container", "[0]", ", 1", ""},
		{"explicit depth counts nested objects", "[\n  {}\n]", ", 1", "JSON line 2, column 3: exceeded maximum JSON nesting depth of 1"},
		{"zero depth", "[]", ", 0", "depth must be positive, got 0"},
		{"negative depth", "[]", ", -1", "depth must be positive, got -1"},
		{"wrong depth type", "[]", ", 1.5", "expected argument #2 to be `INTEGER`"},
		{"too many arguments", "[]", ", 1, 2", "expected between 1 and 2 arguments"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := object.NewEnvironment()
			env.Set("payload", &object.String{Value: tc.payload})
			call := "json_decode(payload" + tc.args + ")"
			if tc.message != "" {
				checkCaughtBuiltinError(t, env, "", call, tc.message)
				return
			}
			if result := Run(call, "test.monkey", "", true, env); result == nil || result.Type() != object.ARRAY_OBJ {
				t.Fatalf("expected the decoded array, got %v", result)
			}
		})
	}
}

// TestJSONDecodePreservesNestedValuesAndIntegerPrecision round-trips nested JSON
// containing the largest signed 64-bit integer.
func TestJSONDecodePreservesNestedValuesAndIntegerPrecision(t *testing.T) {
	const source = `json_encode(json_decode('{"items":[null,true,"hello",9223372036854775807,1.25],"empty":{}}'))`
	const expected = `{"empty":{},"items":[null,true,"hello",9223372036854775807,1.25]}`
	result := Run(source, "test.monkey", "", true, object.NewEnvironment())
	if result == nil || result.Inspect() != expected {
		t.Fatalf("expected %s, got %v", expected, result)
	}
}

// TestJSONEncodeDepth checks that the encoder enforces container nesting limits
// and rejects invalid depth arguments.
func TestJSONEncodeDepth(t *testing.T) {
	for _, tc := range []struct {
		name, call, want, message string
	}{
		{"scalar at depth one", `json_encode("hello", 1)`, `"hello"`, ""},
		{"nested array and hash at limit", `json_encode([{"a": 1}], 2)`, `[{"a":1}]`, ""},
		{"nested array and hash beyond limit", `json_encode([{"a": 1}], 1)`, "", "json_encode: exceeded maximum JSON nesting depth of 1"},
		{"default allows 512 containers", `json_encode(json_decode(payload512, 512))`, strings.Repeat("[", 512) + "null" + strings.Repeat("]", 512), ""},
		{"default rejects deeper input", `json_encode(json_decode(payload513, 513))`, "", "json_encode: exceeded maximum JSON nesting depth of 512"},
		{"explicit depth above default", `json_encode(json_decode(payload513, 513), 513)`, strings.Repeat("[", 513) + "null" + strings.Repeat("]", 513), ""},
		{"zero depth", `json_encode([], 0)`, "", "json_encode: depth must be positive, got 0"},
		{"negative depth", `json_encode([], -1)`, "", "json_encode: depth must be positive, got -1"},
		{"wrong depth type", `json_encode([], 1.5)`, "", "json_encode: expected argument #2 to be `INTEGER`, got `FLOAT`"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := object.NewEnvironment()
			for _, depth := range []int{512, 513} {
				payload := strings.Repeat("[", depth) + "null" + strings.Repeat("]", depth)
				env.Set(fmt.Sprintf("payload%d", depth), &object.String{Value: payload})
			}
			if tc.message != "" {
				checkCaughtBuiltinError(t, env, "", tc.call, tc.message)
				return
			}
			if result := Run(tc.call, "test.monkey", "", true, env); result == nil || result.Inspect() != tc.want {
				t.Fatalf("expected %q, got %v", tc.want, result)
			}
		})
	}
}

// TestJSONAcceptsSharedNoncyclicValues checks that encoding the same array twice
// in one value does not trigger cycle detection.
func TestJSONAcceptsSharedNoncyclicValues(t *testing.T) {
	result := Run("a = [1]\njson_encode([a, a])", "test.monkey", "", true, object.NewEnvironment())
	if result == nil || result.Inspect() != "[[1],[1]]" {
		t.Fatalf("expected shared noncyclic values to encode normally, got %v", result)
	}
}

func checkCaughtBuiltinError(t *testing.T, env *object.Environment, setup, call, message string) *object.Error {
	t.Helper()
	source := setup + "\ntry {\n  " + call + "\n} catch (err) { err }"
	result := Run(source, "builtins.monkey", "", true, env)
	caught, ok := result.(*object.Error)
	if !ok {
		t.Fatalf("expected caught ERROR from %s, got %T (%v)", call, result, result)
	}
	if _, raised := object.AsRaisedError(result); raised {
		t.Fatalf("error escaped catch: %s", caught.Inspect())
	}
	want := token.Position{File: "builtins.monkey", Line: strings.Count(setup, "\n") + 3, Column: strings.IndexByte(call, '(') + 3}
	if caught.Kind != object.RuntimeError || caught.Position != want || !strings.Contains(caught.Message, message) {
		t.Fatalf("got %s; want %s: runtime error containing %q", caught.Inspect(), want, message)
	}
	return caught
}

type failingBuiltinResource struct{}

var errBuiltinTestIO = errors.New("simulated I/O failure")

func (failingBuiltinResource) Read([]byte) (int, error)       { return 0, errBuiltinTestIO }
func (failingBuiltinResource) Write([]byte) (int, error)      { return 0, errBuiltinTestIO }
func (failingBuiltinResource) Seek(int64, int) (int64, error) { return 0, errBuiltinTestIO }
func (failingBuiltinResource) Close() error                   { return errBuiltinTestIO }
