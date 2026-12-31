package evaluator

import (
	"monkey/object"
	"testing"
)

// TestSpreadAndRest covers expansion, ordered hash merging, and rest binding.
func TestSpreadAndRest(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`x = [2, 3]
[1, ...x, 4, ...[]]`, "[1, 2, 3, 4]"},
		{`collect = fn(first = 1, ...rest) { [first, rest] }
[collect(), collect(...[2, 3], 4)]`, "[[1, []], [2, [3, 4]]]"},
		{`collect = fn(...args) { args[0] = 42
[args[0], arguments[0]] }
collect(1)`, "[42, 1]"},
		{`h = {"key": 1}
a = {"key": 0, ...h, "key": 2}
b = {"key": 0, ...h}
[a.key, b.key, h.key]`, "[2, 1, 1]"},
		{`counter = [0]
next = fn() { counter[0] = counter[0] + 1
counter[0] }
h = {"x": next(), ...{"y": next()}, "z": next()}
[h.x, h.y, h.z]`, "[1, 2, 3]"},
	} {
		result := Run(tc.source, "spread.monkey", "", true, object.NewEnvironment())
		if result == nil || result.Inspect() != tc.want {
			t.Errorf("evaluating %q: got %v, want %s", tc.source, result, tc.want)
		}
	}
}

// TestInvalidSpreadOperands verifies that spread failures are catchable and located at the ellipsis.
func TestInvalidSpreadOperands(t *testing.T) {
	for _, tc := range []struct {
		source, message string
		col             int
	}{
		{`[...1]`, "spread: expected an ARRAY, got INTEGER", 2},
		{`len(...{})`, "spread: expected an ARRAY, got HASH", 5},
		{`{...[]}`, "hash spread: expected a HASH, got ARRAY", 2},
	} {
		result := Run("try {\n"+tc.source+"\n} catch (err) { err }", "spread.monkey", "", true, object.NewEnvironment())
		err, ok := result.(*object.Error)
		if !ok || err.Message != tc.message || err.Position.Line != 2 || err.Position.Column != tc.col {
			t.Errorf("evaluating %q: got %v, want error %q at 2:%d", tc.source, result, tc.message, tc.col)
		}
		if _, raised := object.AsRaisedError(result); raised {
			t.Errorf("spread error was not caught: %v", result)
		}
	}
}

// TestPredefinedBindingsCanBeOverriddenAndDeleted verifies ordinary lookup across evaluations.
func TestPredefinedBindingsCanBeOverriddenAndDeleted(t *testing.T) {
	env := object.NewEnvironment()
	result := Run(`print = fn(value) { value + 1 }
VERSION = "custom"
FILE = "changed"
DIR = "elsewhere"
MAIN = false
[print(2), VERSION, FILE, DIR, MAIN]`, "bindings.monkey", "source-dir", true, env)
	if result == nil || result.Inspect() != "[3, custom, changed, elsewhere, false]" {
		t.Fatalf("expected overridden bindings, got %v", result)
	}
	Run(`del print, VERSION, FILE, DIR, MAIN, missing`, "bindings.monkey", "source-dir", true, env)
	if result := Run(`type(print)`, "bindings.monkey", "", true, env); result == nil || result.Inspect() != "BUILTIN" {
		t.Fatalf("expected original print after del, got %v", result)
	}
	if result := Run(`del VERSION
VERSION`, "bindings.monkey", "", true, env); result != VERSION {
		t.Fatalf("expected original VERSION after del, got %v", result)
	}
	if _, ok := env.Get("VERSION"); ok {
		t.Fatal("builtin VERSION should not be stored in the environment")
	}
	if result := Run(`[FILE, DIR, MAIN]`, "bindings.monkey", "source-dir", true, env); result == nil || result.Inspect() != "[bindings.monkey, source-dir, true]" {
		t.Fatalf("expected original source bindings after del, got %v", result)
	}
}

// TestDeleteBuiltinOverride checks lookup after deleting overrides in their own scopes.
func TestDeleteBuiltinOverride(t *testing.T) {
	result := Run(`original = len
len = fn(x) { 99 }
check = fn() {
    len = fn(x) { 42 }
    before = len([])
    del len
    outer = len([])
    del len
    [before, outer, len([])]
}
observed = check()
del len
[...observed, len == original, len([1, 2])]`, "bindings.monkey", "", true, object.NewEnvironment())
	if result == nil || result.Inspect() != "[42, 99, 99, true, 2]" {
		t.Fatalf("expected lexical overrides followed by the original builtin, got %v", result)
	}
}

// TestDeleteItems covers shared containers and left-to-right deletion.
func TestDeleteItems(t *testing.T) {
	source := `arr = [1, 2, 3, 4]
alias = arr
hash = {"name": "Monkey", "nested": {"keep": 42, "drop": 0}}
x = 99
del x, arr[0], arr[1], hash["name"], hash.nested.drop, hash.missing
[alias, hash.name, hash.nested.drop, hash.nested.keep]`
	env := object.NewEnvironment()
	result := Run(source, "delete.monkey", "", true, env)
	if result == nil || result.Inspect() != "[[2, 4], null, null, 42]" {
		t.Fatalf("unexpected remaining items: %v", result)
	}
	if _, ok := env.Get("x"); ok {
		t.Fatal("expected x to be deleted")
	}
}

// TestDeleteOuterContainerItems checks that indexed deletion can mutate an outer container.
func TestDeleteOuterContainerItems(t *testing.T) {
	result := Run(`arr = [1, 2]
hash = {"drop": 3, "keep": 4}
remove = fn() {
    del arr, hash
    del arr[0], hash["drop"]
}
remove()
[arr, hash.drop, hash.keep]`, "delete.monkey", "", true, object.NewEnvironment())
	if result == nil || result.Inspect() != "[[2], null, 4]" {
		t.Fatalf("expected the outer bindings to survive with their items deleted, got %v", result)
	}
}

// TestDeleteFailures checks that invalid syntax is rejected and invalid indices are catchable.
func TestDeleteFailures(t *testing.T) {
	for _, source := range []string{`del "x"`, `del x, 42`, `del x = 1`, `del x,`, `del`} {
		result := Run(source, "delete.monkey", "", true, object.NewEnvironment())
		if err, ok := object.AsRaisedError(result); !ok || err.Kind != object.SyntaxError {
			t.Errorf("expected syntax error for %q, got %v", source, result)
		}
	}
	for _, tc := range []struct{ source, want string }{
		{`del arr[2]`, "del: array index out of range: 2"},
		{`del arr["bad"]`, "del: array index must be an INTEGER, got STRING"},
		{`del hash[[]]`, "del: unusable as hash key: ARRAY"},
		{`del "text"[0]`, "del: cannot delete an item from STRING"},
	} {
		result := Run("arr = [1]\nhash = {}\ntry { "+tc.source+" } catch (err) { err.message }", "delete.monkey", "", true, object.NewEnvironment())
		if result == nil || result.Inspect() != tc.want {
			t.Errorf("evaluating %q: got %v, want %q", tc.source, result, tc.want)
		}
	}
}
