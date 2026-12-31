package typing

import (
	"errors"
	"monkey/object"
	"testing"
)

// TestArgumentCounts checks each count rule at and beyond its boundaries.
func TestArgumentCounts(t *testing.T) {
	for _, tc := range []struct {
		name  string
		check CheckFunc
		count int
		want  string
	}{
		{"exact match", ExactArgs(1), 1, ""},
		{"exact too few", ExactArgs(1), 0, "call: expected exactly 1 argument (0 given)"},
		{"exact too many", ExactArgs(1), 2, "call: expected exactly 1 argument (2 given)"},
		{"minimum match", MinimumArgs(2), 2, ""},
		{"above minimum", MinimumArgs(2), 3, ""},
		{"below minimum", MinimumArgs(2), 1, "call: expected at least 2 arguments (1 given)"},
		{"range lower bound", RangeOfArgs(1, 2), 1, ""},
		{"range upper bound", RangeOfArgs(1, 2), 2, ""},
		{"below range", RangeOfArgs(1, 2), 0, "call: expected between 1 and 2 arguments (0 given)"},
		{"above range", RangeOfArgs(1, 2), 3, "call: expected between 1 and 2 arguments (3 given)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertCheckError(t, Check("call", make([]object.Object, tc.count), tc.check), tc.want)
		})
	}
}

// TestArgumentTypes checks positional rules, wildcard positions, and uniform types.
func TestArgumentTypes(t *testing.T) {
	number := &object.Integer{Value: 1}
	text := &object.String{Value: "one"}
	positional := WithTypes(AnyType, object.STRING_OBJ)
	uniform := AllOfType(object.STRING_OBJ)
	const mismatch = "call: expected argument #2 to be `STRING`, got `INTEGER`"
	for _, tc := range []struct {
		name  string
		check CheckFunc
		args  []object.Object
		want  string
	}{
		{"wildcard and extra", positional, []object.Object{number, text, number}, ""},
		{"missing position", positional, []object.Object{number}, ""},
		{"wrong position", positional, []object.Object{text, number}, mismatch},
		{"uniform match", uniform, []object.Object{text, text}, ""},
		{"uniform mismatch", uniform, []object.Object{text, number}, mismatch},
		{"uniform empty", uniform, nil, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertCheckError(t, Check("call", tc.args, tc.check), tc.want)
		})
	}
}

// TestCheckStopsAtFirstError checks that later validators are skipped.
func TestCheckStopsAtFirstError(t *testing.T) {
	want := errors.New("first validation error")
	got := Check("call", nil, ExactArgs(0), func(string, []object.Object) error {
		return want
	}, func(string, []object.Object) error {
		t.Fatal("check ran after an error")
		return nil
	})
	if got != want {
		t.Fatalf("Check() = %v; want the original error %v", got, want)
	}
}

func assertCheckError(t *testing.T, got error, want string) {
	t.Helper()
	if want == "" && got == nil || got != nil && got.Error() == want {
		return
	}
	t.Errorf("Check() = %v; want error message %q", got, want)
}
