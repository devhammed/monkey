package evaluator

import (
	"errors"
	"fmt"
	"monkey/lexer"
	"monkey/object"
	"monkey/parser"
	"monkey/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestEvalIntegerExpression checks integer literals, negation, and arithmetic
// with mixed operators and parentheses.
func TestEvalIntegerExpression(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"5", 5},
		{"10", 10},
		{"-5", -5},
		{"-10", -10},
		{"5 + 5 + 5 + 5 - 10", 10},
		{"2 * 2 * 2 * 2 * 2", 32},
		{"-50 + 100 + -50", 0},
		{"5 * 2 + 10", 20},
		{"5 + 2 * 10", 25},
		{"20 + 2 * -10", 0},
		{"50 / 2 * 2 + 10", 60},
		{"2 * (5 + 10)", 30},
		{"3 * 3 * 3 + 10", 37},
		{"3 * (3 * 3) + 10", 37},
		{"(5 + 10 * 2 + 15 / 3) * 2 + -10", 50},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testIntegerObject(t, evaluated, tt.expected)
	}
}

// TestEvalFractionalIntegerDivision checks that dividing two integers with a
// non-integral quotient produces a float without truncating the result.
func TestEvalFractionalIntegerDivision(t *testing.T) {
	evaluated := testEval("10 / 4")

	result, ok := evaluated.(*object.Float)
	if !ok {
		t.Fatalf("object is not Float. got=%T (%+v)", evaluated, evaluated)
	}

	if result.Value != 2.5 {
		t.Errorf("object has wrong value. got=%g, want=2.5", result.Value)
	}
}

// TestEvalBooleanExpression checks boolean literals, integer comparisons, and
// boolean equality and inequality.
func TestEvalBooleanExpression(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"true", true},
		{"false", false},
		{"1 < 2", true},
		{"1 > 2", false},
		{"1 < 1", false},
		{"1 > 1", false},
		{"1 == 1", true},
		{"1 != 1", false},
		{"1 == 2", false},
		{"1 != 2", true},
		{"true == true", true},
		{"false == false", true},
		{"true == false", false},
		{"true != false", true},
		{"false != true", true},
		{"(1 < 2) == true", true},
		{"(1 < 2) == false", false},
		{"(1 > 2) == true", false},
		{"(1 > 2) == false", true},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testBooleanObject(t, evaluated, tt.expected)
	}
}

// TestBangOperator checks negation and double negation for booleans and a truthy integer.
func TestBangOperator(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"!true", false},
		{"!false", true},
		{"!5", false},
		{"!!true", true},
		{"!!false", false},
		{"!!5", true},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testBooleanObject(t, evaluated, tt.expected)
	}
}

// TestIfElseExpressions checks branch selection, integer truthiness, and the
// null result of a false condition with no else branch.
func TestIfElseExpressions(t *testing.T) {
	tests := []struct {
		input    string
		expected any
	}{
		{"if (true) { 10 }", 10},
		{"if (false) { 10 }", nil},
		{"if (1) { 10 }", 10},
		{"if (1 < 2) { 10 }", 10},
		{"if (1 > 2) { 10 }", nil},
		{"if (1 > 2) { 10 } else { 20 }", 20},
		{"if (1 < 2) { 10 } else { 20 }", 10},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)
		integer, ok := tt.expected.(int)

		if ok {
			testIntegerObject(t, evaluated, int64(integer))
		} else {
			testNullObject(t, evaluated)
		}
	}
}

// TestReturnStatements checks that return evaluates its operand, exits nested
// conditionals, and skips later statements.
func TestReturnStatements(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"return 10", 10},
		{"return 10\n9", 10},
		{"return 2 * 5\n9", 10},
		{"9\nreturn 2 * 5\n9", 10},
		{`
		if (10 > 1) {
			if (10 > 1) {
				return 10
			}
			return 1
		}`, 10},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)

		testIntegerObject(t, evaluated, tt.expected)
	}
}

// TestErrorHandling checks that evaluation stops with the expected error for
// invalid operators, missing identifiers, and unusable hash keys.
func TestErrorHandling(t *testing.T) {
	tests := []struct {
		input           string
		expectedMessage string
	}{
		{
			"5 + true",
			"type mismatch: INTEGER + BOOLEAN",
		},
		{
			"5 + true\n5",
			"type mismatch: INTEGER + BOOLEAN",
		},
		{
			"-true",
			"unknown operator: -BOOLEAN",
		},
		{
			"true + false",
			"unknown operator: BOOLEAN + BOOLEAN",
		},
		{
			"5\ntrue + false\n5",
			"unknown operator: BOOLEAN + BOOLEAN",
		},
		{
			"if (10 > 1) { true + false }",
			"unknown operator: BOOLEAN + BOOLEAN",
		},
		{
			`if (10 > 1) {
if (10 > 1) {
return true + false
}
return 1
}
`,
			"unknown operator: BOOLEAN + BOOLEAN",
		},
		{
			"foobar",
			"identifier not found: foobar",
		},
		{
			`"Hello" - "World"`,
			"unknown operator: STRING - STRING",
		},
		{
			`{"name": "Monkey"}[fn(x) { x }]`,
			"unusable as hash key: FUNCTION",
		},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		errObj, ok := evaluated.(*object.Error)
		if !ok {
			t.Errorf("no error object returned. got=%T(%+v)",
				evaluated, evaluated)
			continue
		}
		if errObj.Message != tt.expectedMessage {
			t.Errorf("wrong error message. expected=%q, got=%q",
				tt.expectedMessage, errObj.Message)
		}
	}
}

// TestFunctionParameterDefaults checks that omitted arguments get fresh defaults
// that can use earlier parameters and captured variables.
func TestFunctionParameterDefaults(t *testing.T) {
	for _, tc := range []struct{ name, source, want string }{
		{"omitted and explicit", `f = fn(str, depth = 512) { [str, depth] }
		[f("x"), f("x", 64), f("x", null)]`, "[[x, 512], [x, 64], [x, null]]"},
		{"earlier parameters and closure", `base = 2
		f = fn(x = base, y = x * 3, z = y + x) { z }
		[f(), f(4)]`, "[8, 16]"},
		{"evaluated per call and only when omitted", `count = [0]
		next = fn() {
		    count[0] = count[0] + 1
		    count[0]
		}
		f = fn(x = next()) { x }
		[f(), f(99), f(), count[0]]`, "[1, 99, 2, 2]"},
		{"mutable defaults are fresh", `f = fn(items = []) {
		    array_push(items, 1)
		    len(items)
		}
		[f(), f()]`, "[1, 1]"},
		{"arguments contains only supplied values", `f = fn(x, y = 512) { [y, len(arguments)] }
		[f(0), f(0, 32, 99)]`, "[[512, 1], [32, 3]]"},
		{"wrapper around builtin", `decode = fn(str, depth = 512) { json_decode(str, depth) }
		decode("[42]")[0]`, "42"},
		{"callback", `array_map([2], fn(x, i, factor = 3) { x * factor })`, "[6]"},
		{"missing required parameter", `f = fn(x, y = 512) { y }
		try { f() } catch (err) { err.message }`, "f: expected at least 1 argument (0 given)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := Run(tc.source, "test.monkey", "", true, object.NewEnvironment())
			if result == nil || result.Inspect() != tc.want {
				t.Fatalf("expected %q, got %v", tc.want, result)
			}
		})
	}
}

// TestFunctionDefaultErrorPreservesLocation checks that a catchable error in a
// default expression reports both its origin and the function call site.
func TestFunctionDefaultErrorPreservesLocation(t *testing.T) {
	const source = "f = fn(str,\n  depth = missing,\n) { depth }\ntry { f(\"input\") } catch (err) { err }"
	result := Run(source, "test.monkey", "", true, object.NewEnvironment())
	evalErr, ok := result.(*object.Error)
	if !ok {
		t.Fatalf("expected a caught error, got %v", result)
	}
	if _, raised := object.AsRaisedError(evalErr); raised {
		t.Fatal("default expression error escaped catch")
	}
	want := "test.monkey:2:11: RuntimeError: identifier not found: missing\n  called from test.monkey:4:8 (f)"
	if got := evalErr.Inspect(); got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

// TestFunctionObject checks that evaluating a function literal retains its
// parameter and body in the resulting function object.
func TestFunctionObject(t *testing.T) {
	input := "fn(x) { x + 2 }"
	evaluated := testEval(input)
	fn, ok := evaluated.(*object.Function)

	if !ok {
		t.Fatalf("object is not Function. got=%T (%+v)", evaluated, evaluated)
	}

	if len(fn.Parameters) != 1 {
		t.Fatalf("function has wrong parameters. Parameters=%+v",
			fn.Parameters)
	}

	if fn.Parameters[0].String() != "x" {
		t.Fatalf("parameter is not 'x'. got=%q", fn.Parameters[0])
	}

	expectedBody := "(x + 2)"

	if fn.Body.String() != expectedBody {
		t.Fatalf("body is not %q. got=%q", expectedBody, fn.Body.String())
	}
}

// TestFunctionApplication checks argument evaluation and explicit and implicit
// return values in named and anonymous calls.
func TestFunctionApplication(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"identity = fn(x) { x }\nidentity(5)", 5},
		{"identity = fn(x) { return x }\nidentity(5)", 5},
		{"double = fn(x) { x * 2 }\ndouble(5)", 10},
		{"add = fn(x, y) { x + y }\nadd(5, 5)", 10},
		{"add = fn(x, y) { x + y }\nadd(5 + 5, add(5, 5))", 20},
		{"fn(x) { x }(5)", 5},
	}

	for _, tt := range tests {
		testIntegerObject(t, testEval(tt.input), tt.expected)
	}
}

// TestClosures checks that a returned function can still use a parameter from
// its enclosing call.
func TestClosures(t *testing.T) {
	input := `
newAdder = fn(x) {
fn(y) { x + y }
}
addTwo = newAdder(2)
addTwo(2)`

	testIntegerObject(t, testEval(input), 4)
}

// TestStringLiteral checks that a quoted literal evaluates to a string object
// containing the text without the quotes.
func TestStringLiteral(t *testing.T) {
	input := `"Hello World!"`
	evaluated := testEval(input)
	str, ok := evaluated.(*object.String)

	if !ok {
		t.Fatalf("object is not String. got=%T (%+v)", evaluated, evaluated)
	}

	if str.Value != "Hello World!" {
		t.Errorf("String has wrong value. got=%q", str.Value)
	}
}

// TestStringConcatenation checks that chained addition joins strings in order.
func TestStringConcatenation(t *testing.T) {
	input := `"Hello" + " " + "World!"`
	evaluated := testEval(input)
	str, ok := evaluated.(*object.String)

	if !ok {
		t.Fatalf("object is not String. got=%T (%+v)", evaluated, evaluated)
	}

	if str.Value != "Hello World!" {
		t.Errorf("String has wrong value. got=%q", str.Value)
	}
}

// TestBuiltinFunctions checks string lengths and the errors len raises for an
// unsupported argument type or an incorrect argument count.
func TestBuiltinFunctions(t *testing.T) {
	tests := []struct {
		input    string
		expected any
	}{
		{`len("")`, 0},
		{`len("four")`, 4},
		{`len("hello world")`, 11},
		{`len({})`, 0},
		{`len({"a": 1, "b": null})`, 2},
		{`len({"a": 1, "a": 2})`, 1},
		{`len(1)`, "len: expected an ARRAY, a HASH, or a STRING, got INTEGER"},
		{`len("one", "two")`, "len: expected exactly 1 argument (2 given)"},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)

		switch expected := tt.expected.(type) {
		case int:
			testIntegerObject(t, evaluated, int64(expected))
		case string:
			errObj, ok := evaluated.(*object.Error)

			if !ok {
				t.Errorf("object is not Error. got=%T (%+v)",
					evaluated, evaluated)
				continue
			}

			if errObj.Message != expected {
				t.Errorf("wrong error message. expected=%q, got=%q",
					expected, errObj.Message)
			}
		}
	}
}

// TestArrayLiterals checks that array element expressions are evaluated and
// their results stored in order.
func TestArrayLiterals(t *testing.T) {
	input := "[1, 2 * 2, 3 + 3]"
	evaluated := testEval(input)
	result, ok := evaluated.(*object.Array)

	if !ok {
		t.Fatalf("object is not Array. got=%T (%+v)", evaluated, evaluated)
	}

	if len(result.Elements) != 3 {
		t.Fatalf("array has wrong num of elements. got=%d",
			len(result.Elements))
	}

	testIntegerObject(t, result.Elements[0], 1)
	testIntegerObject(t, result.Elements[1], 4)
	testIntegerObject(t, result.Elements[2], 6)
}

// TestArrayIndexExpressions checks literal and computed indices and the null
// result of negative or out-of-range indices.
func TestArrayIndexExpressions(t *testing.T) {
	tests := []struct {
		input    string
		expected any
	}{
		{
			"[1, 2, 3][0]",
			1,
		},
		{
			"[1, 2, 3][1]",
			2,
		},
		{
			"[1, 2, 3][2]",
			3,
		},
		{
			"i = 0\n[1][i]",
			1,
		},
		{
			"[1, 2, 3][1 + 1]",
			3,
		},
		{
			"myArray = [1, 2, 3]\nmyArray[2]",
			3,
		},
		{
			"myArray = [1, 2, 3]\nmyArray[0] + myArray[1] + myArray[2]",
			6,
		},
		{
			"myArray = [1, 2, 3]\ni = myArray[0]\nmyArray[i]",
			2,
		},
		{
			"[1, 2, 3][3]",
			nil,
		},
		{
			"[1, 2, 3][-1]",
			nil,
		},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)
		integer, ok := tt.expected.(int)

		if ok {
			testIntegerObject(t, evaluated, int64(integer))
		} else {
			testNullObject(t, evaluated)
		}
	}
}

// TestHashLiterals checks that key and value expressions are evaluated in a
// hash literal containing string, integer, and boolean keys.
func TestHashLiterals(t *testing.T) {
	input := `two = "two"
{
"one": 10 - 9,
two: 1 + 1,
"thr" + "ee": 6 / 2,
4: 4,
true: 5,
false: 6,
}`
	evaluated := testEval(input)
	result, ok := evaluated.(*object.Hash)

	if !ok {
		t.Fatalf("Eval didn't return Hash. got=%T (%+v)", evaluated, evaluated)
	}

	expected := map[object.HashKey]int64{
		testHashKey(t, &object.String{Value: "one"}):   1,
		testHashKey(t, &object.String{Value: "two"}):   2,
		testHashKey(t, &object.String{Value: "three"}): 3,
		testHashKey(t, &object.Integer{Value: 4}):      4,
		testHashKey(t, TRUE):                           5,
		testHashKey(t, FALSE):                          6,
	}

	if len(result.Pairs) != len(expected) {
		t.Fatalf("Hash has wrong num of pairs. got=%d", len(result.Pairs))
	}

	for expectedKey, expectedValue := range expected {
		pair, ok := result.Pairs[expectedKey]

		if !ok {
			t.Errorf("no pair for given key in Pairs")
		}

		testIntegerObject(t, pair.Value, expectedValue)
	}
}

// TestHashIndexExpressions checks lookups with string, integer, and boolean
// keys and the null result of missing keys.
func TestHashIndexExpressions(t *testing.T) {
	tests := []struct {
		input    string
		expected any
	}{
		{
			`{"foo": 5}["foo"]`,
			5,
		},
		{
			`{"foo": 5}["bar"]`,
			nil,
		},
		{
			`key = "foo"
			{"foo": 5}[key]`,
			5,
		},
		{
			`{}["foo"]`,
			nil,
		},
		{
			`{5: 5}[5]`,
			5,
		},
		{
			`{true: 5}[true]`,
			5,
		},
		{
			`{false: 5}[false]`,
			5,
		},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)
		integer, ok := tt.expected.(int)

		if ok {
			testIntegerObject(t, evaluated, int64(integer))
		} else {
			testNullObject(t, evaluated)
		}
	}
}

func testNullObject(t *testing.T, obj object.Object) bool {
	if obj != NULL {
		t.Errorf("object is not NULL. got=%T (%+v)", obj, obj)

		return false
	}

	return true
}

func testEval(input string) object.Object {
	l := lexer.New(input)
	p := parser.New(l)
	program := p.ParseProgram()
	env := object.NewEnvironment()

	return Eval(program, env)
}

func testBooleanObject(t *testing.T, obj object.Object, expected bool) bool {
	result, ok := obj.(*object.Boolean)

	if !ok {
		t.Errorf("object is not Boolean. got=%T (%+v)", obj, obj)
		return false
	}

	if result.Value != expected {
		t.Errorf("object has wrong value. got=%t, want=%t",
			result.Value, expected)

		return false
	}

	return true
}

func testIntegerObject(t *testing.T, obj object.Object, expected int64) bool {
	result, ok := obj.(*object.Integer)

	if !ok {
		t.Errorf("object is not Integer. got=%T (%+v)", obj, obj)
		return false
	}

	if result.Value != expected {
		t.Errorf("object has wrong value. got=%d, want=%d",
			result.Value, expected)

		return false
	}

	return true
}

func testHashKey(t *testing.T, obj object.Hashable) object.HashKey {
	t.Helper()

	key, err := obj.HashKey()
	if err != nil {
		t.Fatalf("HashKey() returned error: %v", err)
	}

	return key
}

// TestMathBuiltins checks arithmetic, numeric types, ranges, and constants.
func TestMathBuiltins(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`[math_abs(-2), math_floor(-1.5), math_ceil(-1.5), math_round(-1.5), math_trunc(-1.5)]`, `[2, -2, -1, -2, -1]`},
		{`[math_sqrt(9), math_cbrt(-8), math_pow(2, 4), math_hypot(3, 4), math_mod(5, 2)]`, `[3, -2, 16, 5, 1]`},
		{`[math_exp(0), math_log(E), math_log2(8), math_log10(100), math_cos(0), math_sin(0), math_tan(0)]`, `[1, 1, 3, 2, 1, 0, 0]`},
		{`[math_asin(0), math_acos(1), math_atan(0), math_atan2(0, 1)]`, `[0, 0, 0, 0]`},
		{`[math_min(3, 2.5, 7), math_max(9007199254740992.0, 9007199254740993), math_clamp(-1, 0, 1)]`, `[2.5, 9007199254740993, 0]`},
		{`[TAU == 2 * PI, DEG_TO_RAD == PI / 180, RAD_TO_DEG == 180 / PI, FLOAT_MAX > 1, FLOAT_EPSILON > 0]`, `[true, true, true, true, true]`},
		{`[INT_MIN, INT_MAX, FLOAT_MIN == -FLOAT_MAX, type(INT_MIN), type(INT_MAX), type(FLOAT_MIN)]`, `[-9223372036854775808, 9223372036854775807, true, INTEGER, INTEGER, FLOAT]`},
	} {
		t.Run(tc.source, func(t *testing.T) {
			result := Run(tc.source, "builtins.monkey", "", true, object.NewEnvironment())
			if result == nil || result.Inspect() != tc.want {
				t.Fatalf("got %v; want %s", result, tc.want)
			}
		})
	}
}

// TestStringBuiltins checks Unicode operations, search, splitting, and formatting.
func TestStringBuiltins(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`[str_chars("é😀x"), len("é😀x"), str_chars("")]`, `[3, 7, 0]`},
		{`[str_reverse("hello"), str_reverse("é😀x"), str_reverse("")]`, `[olleh, x😀é, ]`},
		{`[str_slice("é😀x", 1, -1), str_slice("é😀x", -2), str_slice("abc", 2, 1)]`, `[😀, 😀x, ]`},
		{`[str_upper("café"), str_lower("ÉCOLE"), str_ucfirst("éclair"), str_ucwords("élan élise")]`, "[CAFÉ, école, Éclair, Élan\u2003Élise]"},
		{`[str_index("é😀x", "x"), str_index("abc", "z"), str_contains("é😀x", "😀"), str_has_prefix("abc", "ab"), str_has_suffix("abc", "bc")]`, `[2, -1, true, true, true]`},
		{`[str_split("a,,b", ","), str_split("é😀", ""), str_trim("  x  "), str_replace("aba", "a", "é"), str_repeat("😀", 2)]`, `[[a, , b], [é, 😀], x, ébé, 😀😀]`},
		{`str_format("%s %04d %.2f %t %v %%", "%!", 7, 2.5, true, [1, "a"])`, `%! 0007 2.50 true [1, a] %`},
	} {
		t.Run(tc.source, func(t *testing.T) {
			result := Run(tc.source, "builtins.monkey", "", true, object.NewEnvironment())
			if result == nil || result.Inspect() != tc.want {
				t.Fatalf("got %v; want %s", result, tc.want)
			}
		})
	}
}

// TestArrayBuiltins checks mutations, copying, sorting, searching, and callbacks.
func TestArrayBuiltins(t *testing.T) {
	for _, tc := range []struct{ name, source, want string }{
		{"mutation", `arr = [1, 2, 3]
last = array_pop(arr)
first = array_shift(arr)
array_unshift(arr, 4, 5)
[last, first, arr, array_pop([]), array_shift([])]`, `[3, 1, [4, 5, 2], null, null]`},
		{"copies", `arr = [3, 1, 2]
part = array_slice(arr, -2, 9)
part[0] = 42
[array_reverse(arr), array_concat(arr, [], [4]), array_sort(arr), array_sort(["b", "a"], DESC), arr, part]`, `[[2, 1, 3], [3, 1, 2, 4], [1, 2, 3], [b, a], [3, 1, 2], [42, 2]]`},
		{"explicit sort order", `[ASC, DESC, array_sort([3, 1, 2], ASC), array_sort([3, 1, 2], "DESC")]`, `[ASC, DESC, [1, 2, 3], [3, 2, 1]]`},
		{"search and join", `[array_index([1, 2], 2.0), array_index([], "a"), array_contains(["a"], "a"), array_join(["a", "b"], "-")]`, `[1, -1, true, a-b]`},
		{"filter", `array_filter([4, 5, 6], fn(value, index) { index > 0 })`, `[5, 6]`},
		{"callback mutation", `arr = [1, 2, 3]
values = array_map(arr, fn(value) {
    array_pop(arr)
    value
})
[values, arr]`, `[[1, 2, 3], []]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := Run(tc.source, "builtins.monkey", "", true, object.NewEnvironment())
			if result == nil || result.Inspect() != tc.want {
				t.Fatalf("got %v; want %s", result, tc.want)
			}
		})
	}
}

// TestArraySortComparator checks stable custom ordering without changing the input.
func TestArraySortComparator(t *testing.T) {
	result := Run(`rows = [{"id": "a", "rank": 2}, {"id": "b", "rank": 1}, {"id": "c", "rank": 2}]
sorted = array_sort(rows, fn(a, b) { (a.rank - b.rank) / 2.0 })
ids = fn(values) { array_map(values, fn(value) { value.id }) }
[ids(sorted), ids(rows), array_sort([1, 3, 2], fn(a, b) { b - a })]`, "sort.monkey", "", true, object.NewEnvironment())
	if result == nil || result.Inspect() != "[[b, a, c], [a, b, c], [3, 2, 1]]" {
		t.Fatalf("expected stable custom ordering on a copy, got %v", result)
	}
}

// TestArraySortComparatorError checks that the first raised error stops callback execution.
func TestArraySortComparatorError(t *testing.T) {
	result := Run(`calls = [0]
saved = error("cannot compare")
values = [3, 1, 2]
try {
    array_sort(values, fn(a, b) {
        calls[0] = calls[0] + 1
        throw saved
    })
} catch (err) { [err == saved, calls[0], values] }`, "sort.monkey", "", true, object.NewEnvironment())
	if result == nil || result.Inspect() != "[true, 1, [3, 1, 2]]" {
		t.Fatalf("expected the original error after one comparator call, got %v", result)
	}
}

// TestUtilityBuiltinErrors checks that invalid values produce catchable, located errors.
func TestUtilityBuiltinErrors(t *testing.T) {
	for _, tc := range []struct{ name, setup, call, want string }{
		{"math type", "", `math_pow(2, "x")`, `math_pow: expected argument #2`},
		{"math domain", "", `math_sqrt(-1)`, `math_sqrt: non-finite result`},
		{"math overflow", "", `math_exp(1000)`, `math_exp: non-finite result`},
		{"integer overflow", "", `math_abs(-9223372036854775807 - 1)`, `math_abs: integer overflow`},
		{"clamp bounds", "", `math_clamp(0, 1, -1)`, `math_clamp: lower bound`},
		{"repeat count", "", `str_repeat("x", -1)`, `str_repeat: count must not be negative`},
		{"format directive", "", `str_format("%z", 1)`, `str_format: invalid or unsupported format directive`},
		{"format missing value", "", `str_format("%d")`, `str_format: missing value #1`},
		{"format extra value", "", `str_format("%%", 1)`, `str_format: expected 0 values, got 1`},
		{"format type", "", `str_format("%d", "a")`, `str_format: %d does not accept STRING`},
		{"format cycle", "a = [null]\na[0] = a", `str_format("%v", a)`, `str_format: value #1: cyclic reference`},
		{"filter callback type", "", `array_filter([], 1)`, `array_filter: second argument must be callable`},
		{"filter propagates callback errors", "", `array_filter([1], len)`, `len: expected exactly 1 argument (2 given)`},
		{"join element type", "", `array_join(["a", 1])`, "array_join: expected element at index 1 to be `STRING`"},
		{"sort element type", "", `array_sort([1, "a"])`, `array_sort: expected only strings or only numbers`},
		{"sort option type", "", `array_sort([], true)`, `array_sort: second argument must be ASC, DESC, or a function, got BOOLEAN`},
		{"sort option value", "", `array_sort([], "desc")`, `array_sort: second argument must be ASC, DESC, or a function, got "desc"`},
		{"sort comparator result type", "", `array_sort([2, 1], fn(a, b) { true })`, `array_sort: comparator must return an INTEGER or FLOAT, got BOOLEAN`},
		{"sort comparator non-finite result", "", `array_sort([2, 1], fn(a, b) { FLOAT_MAX * 2 })`, `array_sort: comparator must return a finite number`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkCaughtBuiltinError(t, object.NewEnvironment(), tc.setup, tc.call, tc.want)
		})
	}
}

// TestRegexBuiltins covers matching, captures, replacement, and zero-width matches.
func TestRegexBuiltins(t *testing.T) {
	for _, tc := range []struct{ name, source, want string }{
		{"match", `[regex_match("[0-9]+", "item42"), regex_match("^[0-9]+$", "item42"), regex_match("(?i)^é$", "É")]`, `[true, false, true]`},
		{"captures", `[regex_find("(a)?(b)", "b"), regex_find("x", "b"), regex_find_all("([a-z])([0-9])", "a1 b2"), regex_find_all("x", "b")]`, `[[b, null, b], null, [[a1, a, 1], [b2, b, 2]], []]`},
		{"empty capture", `match = regex_find("(a)?()", "b")
[match[0] == "", match[1] == null, match[2] == ""]`, `[true, true, true]`},
		{"replacement references", `regex_replace("(?P<key>[a-z]+)=([0-9]+)", "a=1 b=2", "${key}:$2 $$")`, `a:1 $ b:2 $`},
		{"callback replacement", `regex_replace_func("([a-z])([0-9])", "a1 b2", fn(match, groups) { str_upper(groups[1]) + ":" + groups[2] + "(" + match + ")" })`, `A:1(a1) B:2(b2)`},
		{"literal callback result", `regex_replace_func("(a)", "a", fn(match) { "$1" })`, `$1`},
		{"zero-width callback match", `regex_replace_func("", "é😀", fn(match) { "|" })`, `|é|😀|`},
		{"no callback on no match", `regex_replace_func("x", "abc", fn(match) { throw error("unexpected call") })`, `abc`},
		{"split", `regex_split("[, ]+", "one, two three")`, `[one, two, three]`},
		{"quote", `pattern = "^" + regex_quote("a+b?") + "$"
[regex_match(pattern, "a+b?"), regex_match(pattern, "ab")]`, `[true, false]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := Run(tc.source, "regex.monkey", "", true, object.NewEnvironment())
			if result == nil || result.Inspect() != tc.want {
				t.Fatalf("got %v; want %s", result, tc.want)
			}
		})
	}
}

// TestRegexBuiltinErrors checks that pattern and callback errors can be caught.
func TestRegexBuiltinErrors(t *testing.T) {
	for _, tc := range []struct{ call, want string }{
		{`regex_match("[", "text")`, `regex_match: invalid pattern:`},
		{`regex_replace("(", "text", "x")`, `regex_replace: invalid pattern:`},
		{`regex_replace_func("(", "text", fn(match) { match })`, `regex_replace_func: invalid pattern:`},
		{`regex_replace_func("x", "text", 1)`, `regex_replace_func: third argument must be callable, got INTEGER`},
		{`regex_replace_func("x", "text", fn(match) { 1 })`, `regex_replace_func: callback must return a STRING, got INTEGER`},
	} {
		t.Run(tc.call, func(t *testing.T) {
			checkCaughtBuiltinError(t, object.NewEnvironment(), "", tc.call, tc.want)
		})
	}

	result := Run(`replace = fn(match) { throw error("callback error", "CustomError") }
try {
    regex_replace_func("x", "x", replace)
} catch (err) { [err.kind, err.message, err.line] }`, "regex.monkey", "", true, object.NewEnvironment())
	if result == nil || result.Inspect() != "[CustomError, callback error, 1]" {
		t.Fatalf("expected the callback's own error and location, got %v", result)
	}
}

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

// TestBuiltinRuntimeErrorsAreCatchable covers errors from I/O, module loading,
// JSON operations, cyclic values, invalid range steps, and callbacks.
func TestBuiltinRuntimeErrorsAreCatchable(t *testing.T) {
	missing := fmt.Sprintf("%q", filepath.Join(t.TempDir(), "missing.monkey"))
	for _, tc := range []struct {
		name, setup, call, message string
	}{
		{"negative read", "", "read(STDIN, -1)", "read: length must not be negative"},
		{"negative write", "", `write(TARGET, "test", -1)`, "write: length must not be negative"},
		{"file open", "", "open(" + missing + ")", "open:"},
		{"missing module", "", "require(" + missing + ")", "require: failed to read file"},
		{"invalid seek", "", "seek(STDIN, 0, 100)", "seek: invalid whence 100"},
		{"host read error", "", "read(TARGET, 1)", "read: simulated I/O error"},
		{"host write error", "", `write(TARGET, "test")`, "write: simulated I/O error"},
		{"host seek error", "", "seek(TARGET, 0)", "seek: simulated I/O error"},
		{"host close error", "", "close(TARGET)", "close: simulated I/O error"},
		{"host input error", "", "input()", "input: simulated I/O error"},
		{"host print error", "", `print("test")`, "print: simulated I/O error"},
		{"bad JSON", "", `json_decode("{broken")`, "json_decode:"},
		{"unsupported JSON value", "", `json_encode(TARGET)`, "unsupported object type RESOURCE"},
		{"cyclic JSON", `a = [null]
		h = {"items": a}
		a[0] = h`, `json_encode(a)`, "json_encode: cyclic reference"},
		{"cyclic print", "a = [null]\na[0] = a", `print(a)`, "print: cyclic reference"},
		{"zero range step", "", "range(0, 10, 0)", "step must be positive"},
		{"array callback builtin error", "", "array_each([1], len)", "len: expected exactly"},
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

var errBuiltinTestIO = errors.New("simulated I/O error")

func (failingBuiltinResource) Read([]byte) (int, error)       { return 0, errBuiltinTestIO }
func (failingBuiltinResource) Write([]byte) (int, error)      { return 0, errBuiltinTestIO }
func (failingBuiltinResource) Seek(int64, int) (int64, error) { return 0, errBuiltinTestIO }
func (failingBuiltinResource) Close() error                   { return errBuiltinTestIO }

// TestLocatedErrors checks the kind, message, and source location of lexical,
// syntax, and runtime errors.
func TestLocatedErrors(t *testing.T) {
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
			evalErr, ok := result.(*object.Error)
			if !ok {
				t.Fatalf("expected error, got %T (%v)", result, result)
			}
			want := token.Position{File: "test.monkey", Line: tc.line, Column: tc.col}
			if evalErr.Position != want || evalErr.Kind != tc.kind || !strings.Contains(evalErr.Message, tc.message) {
				t.Fatalf("got %s; want %s: %s: %s", evalErr.Inspect(), want, tc.kind, tc.message)
			}
			if !strings.HasPrefix(evalErr.Inspect(), want.String()+": ") {
				t.Fatalf("missing location prefix: %s", evalErr.Inspect())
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
	if saved, ok := env.Get("saved"); !ok || saved.(*object.Error).Position.Line != 0 {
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
// stored, or explicitly rethrown without propagating automatically as a raised error.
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

// TestParseReportsIndependentErrorsWithoutExecuting checks that a syntax error
// and a separate lexical error are both reported without running the program.
func TestParseReportsIndependentErrorsWithoutExecuting(t *testing.T) {
	env := object.NewEnvironment()
	result := Run("x = 1\nfn(42) {}\n@", "test.monkey", "", true, env)
	evalErr, ok := result.(*object.Error)
	if !ok || evalErr.Kind != object.SyntaxError || len(evalErr.Additional) != 1 || evalErr.Additional[0].Kind != object.LexicalError {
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
	evalErr, ok := result.(*object.Error)
	if !ok || evalErr.Message != "boom" {
		t.Fatalf("expected original error, got %v", result)
	}
	if value, ok := env.Get("cleaned"); !ok || value.Inspect() != "true" {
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
		evalErr, ok := object.AsRaisedError(result)
		if !ok || !strings.Contains(evalErr.Inspect(), tc.want) {
			t.Errorf("expected trace containing %q, got %v", tc.want, result)
		}
	}
}

// TestRethrowKeepsPositionAndCallers checks that rethrowing preserves the
// original throw position and caller trace.
func TestRethrowKeepsPositionAndCallers(t *testing.T) {
	const source = "f = fn() {\n  throw error(\"boom\")\n}\ntry { f() } catch (e) { throw e } finally {}"
	result := Run(source, "test.monkey", "", true, object.NewEnvironment())
	evalErr, ok := result.(*object.Error)
	if !ok {
		t.Fatalf("expected uncaught error, got %T", result)
	}
	want := "test.monkey:2:3: RuntimeError: boom\n  called from test.monkey:4:8 (f)"
	if evalErr.Inspect() != want {
		t.Fatalf("got %q; want %q", evalErr.Inspect(), want)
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
		evalErr, ok := result.(*object.Error)
		if !ok || evalErr.Kind != tc.kind || evalErr.Position.File != file || evalErr.Position.Line != 2 {
			t.Fatalf("expected located %s from required file, got %v", tc.kind, result)
		}
		if !strings.Contains(evalErr.Inspect(), "called from main.monkey:1:8 (require)") {
			t.Fatalf("missing require call site: %s", evalErr.Inspect())
		}
		caught := Run(fmt.Sprintf("try { require(%q) } catch (e) { e.file }", file), "main.monkey", dir, true, object.NewEnvironment())
		if caught == nil || caught.Inspect() != file {
			t.Fatalf("expected caught error with module path, got %v", caught)
		}
	}
}

// TestRequireCachesAcrossCallsAndModules checks that direct and indirect loads
// share one module instance per runtime, even when paths differ.
func TestRequireCachesAcrossCallsAndModules(t *testing.T) {
	dir := t.TempDir()
	leaf := writeModule(t, dir, "leaf.monkey", moduleExecutionMarker(dir)+`Value = 42`)
	parent := writeModule(t, dir, "parent.monkey", `Leaf = require(DIR + "/leaf.monkey")`)
	env := object.NewEnvironment()
	source := fmt.Sprintf(`
load = fn() { require(%q) }
first = load().Leaf
second = require(%q)
[first == second, second.Value]`, parent, dir+string(filepath.Separator)+"."+string(filepath.Separator)+"leaf.monkey")
	assertModuleResult(t, Run(source, "main.monkey", dir, true, env), "[true, 42]")
	assertModuleResult(t, Run(fmt.Sprintf(`require(%q) == first`, leaf), "main.monkey", dir, true, env), "true")
	assertModuleExecutions(t, dir, 1)

	otherEnv := object.NewEnvironment()
	assertModuleResult(t, Run(fmt.Sprintf(`require(%q).Value`, leaf), "main.monkey", dir, true, otherEnv), "42")
	assertModuleExecutions(t, dir, 2)
}

// TestRequireSourceDefaults checks that module functions keep their own source metadata.
func TestRequireSourceDefaults(t *testing.T) {
	dir := t.TempDir()
	file := writeModule(t, dir, "source.monkey", `FILE = "override"
DIR = "override"
MAIN = true
del FILE, DIR, MAIN
Source = fn() { [FILE, DIR, MAIN] }`)
	source := fmt.Sprintf(`module = require(%q)
[module.Source(), module.FILE, module.DIR, module.MAIN, FILE, DIR, MAIN]`, file)
	result := Run(source, "main.monkey", "main-dir", true, object.NewEnvironment())
	assertModuleResult(t, result, fmt.Sprintf("[[%s, %s, false], null, null, null, main.monkey, main-dir, true]", file, dir))
}

// TestRequireResolvesSymlinkAliases checks that a symlink and its target share
// one cached module instance.
func TestRequireResolvesSymlinkAliases(t *testing.T) {
	dir := t.TempDir()
	file := writeModule(t, dir, "original.monkey", moduleExecutionMarker(dir))
	alias := filepath.Join(dir, "alias.monkey")
	if err := os.Symlink(file, alias); err != nil {
		t.Skipf("cannot create symlink: %v", err)
	}
	source := fmt.Sprintf(`require(%q) == require(%q)`, alias, file)
	assertModuleResult(t, Run(source, "main.monkey", dir, true, object.NewEnvironment()), "true")
	assertModuleExecutions(t, dir, 1)
}

// TestRequireCachesModuleErrorsWithoutCachingCallerTrace checks that a module
// that raises an error runs once but each load reports its own call site.
func TestRequireCachesModuleErrorsWithoutCachingCallerTrace(t *testing.T) {
	dir := t.TempDir()
	file := writeModule(t, dir, "broken.monkey", moduleExecutionMarker(dir)+`throw error("broken")`)
	env := object.NewEnvironment()
	source := fmt.Sprintf("try { require(%q) } catch (err) { first = err }\ntry { require(%q) } catch (err) { second = err }\nfirst == second", file, file)
	assertModuleResult(t, Run(source, "main.monkey", dir, true, env), "true")
	assertModuleExecutions(t, dir, 1)
	binding, ok := env.Get("second")
	evalErr, isError := binding.(*object.Error)
	if !ok || !isError || evalErr.Position.File != file || len(evalErr.Trace) != 1 || evalErr.Trace[0].Position.Line != 2 {
		t.Fatalf("expected module origin and only the second call site, got %v", binding)
	}
}

// TestRequireRejectsCircularLoads checks that a two-module dependency cycle
// raises an error naming the module being loaded again.
func TestRequireRejectsCircularLoads(t *testing.T) {
	dir := t.TempDir()
	first := writeModule(t, dir, "first.monkey", `require(DIR + "/second.monkey")`)
	writeModule(t, dir, "second.monkey", `require(DIR + "/first.monkey")`)
	result := Run(fmt.Sprintf(`require(%q)`, first), "main.monkey", dir, true, object.NewEnvironment())
	evalErr, ok := object.AsRaisedError(result)
	if !ok || !strings.Contains(evalErr.Message, "require: circular load") || !strings.Contains(evalErr.Message, "first.monkey") {
		t.Fatalf("expected circular load error, got %v", result)
	}
}

// TestRequireDoesNotReexecuteEntryScript checks that requiring the running entry
// script reports a circular load instead of executing it again.
func TestRequireDoesNotReexecuteEntryScript(t *testing.T) {
	dir := t.TempDir()
	source := `print("main loaded")
	try { require(FILE) } catch (err) { err.message }`
	file := writeModule(t, dir, "main.monkey", source)
	env, output := moduleTestEnvironment()
	result := Run(source, file, dir, true, env)
	if result == nil || !strings.HasPrefix(result.Inspect(), "require: circular load") {
		t.Fatalf("expected a circular load error from requiring the entry script, got %v", result)
	}
	if got := output.String(); got != "main loaded\n" {
		t.Fatalf("expected one execution of the entry script, got %q", got)
	}
}

func moduleExecutionMarker(dir string) string {
	return fmt.Sprintf("marker = open(%q, \"a\")\nwrite(marker, \"x\")\nclose(marker)\n", filepath.Join(dir, "executions"))
}

func assertModuleExecutions(t *testing.T, dir string, want int) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "executions"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != strings.Repeat("x", want) {
		t.Fatalf("expected %d execution markers, got %q", want, data)
	}
}

func writeModule(t *testing.T, dir, name, source string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func moduleTestEnvironment() (*object.Environment, *strings.Builder) {
	env := object.NewEnvironment()
	output := &strings.Builder{}
	env.Set("STDOUT", &object.Resource{Kind: "TEST", Handle: output})
	return env, output
}

func assertModuleResult(t *testing.T, result object.Object, expected string) {
	t.Helper()
	if result == nil || result.Inspect() != expected {
		t.Fatalf("expected %q, got %v", expected, result)
	}
}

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

// TestInvalidSpreadOperands verifies that spread errors are catchable and located at the ellipsis.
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

// TestDeleteErrors checks that invalid syntax is rejected and invalid indices are catchable.
func TestDeleteErrors(t *testing.T) {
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
