package evaluator

import (
	"monkey/lexer"
	"monkey/object"
	"monkey/parser"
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
		{`len(1)`, "len: expected an ARRAY or a STRING, got INTEGER"},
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
