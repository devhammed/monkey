package parser

import (
	"fmt"
	"monkey/ast"
	"monkey/lexer"
	"monkey/token"
	"strings"
	"testing"
)

// TestComments checks that hash-prefixed lines, including a shebang, become
// comment statements whose text retains the characters after the hash.
func TestComments(t *testing.T) {
	tests := []struct {
		input           string
		expectedComment string
	}{
		{"#!monkey", "!monkey"},
		{"# foo", " foo"},
		{"  # foo", " foo"},
	}

	for _, tt := range tests {
		l := lexer.New(tt.input)
		p := New(l)
		program := p.ParseProgram()

		checkParserErrors(t, p)

		if len(program.Statements) != 1 {
			t.Fatalf("program.Statements does not contain 1 statements. got=%d",
				len(program.Statements))
		}

		comment := program.Statements[0]

		if !testComment(t, comment, tt.expectedComment) {
			return
		}
	}
}

// TestReturnStatements checks the AST for return statements with integer,
// boolean, and identifier operands.
func TestReturnStatements(t *testing.T) {
	tests := []struct {
		input         string
		expectedValue any
	}{
		{"return 5", 5},
		{"return true", true},
		{"return foobar", "foobar"},
	}

	for _, tt := range tests {
		l := lexer.New(tt.input)
		p := New(l)
		program := p.ParseProgram()

		checkParserErrors(t, p)

		if len(program.Statements) != 1 {
			t.Fatalf("program.Statements does not contain 1 statements. got=%d",
				len(program.Statements))
		}

		stmt := program.Statements[0]
		returnStmt, ok := stmt.(*ast.ReturnStatement)

		if !ok {
			t.Fatalf("stmt not *ast.returnStatement. got=%T", stmt)
		}

		if returnStmt.TokenLiteral() != "return" {
			t.Fatalf("returnStmt.TokenLiteral not 'return', got %q",
				returnStmt.TokenLiteral())
		}

		if testLiteralExpression(t, returnStmt.ReturnValue, tt.expectedValue) {
			return
		}
	}
}

// TestIdentifierExpression checks that an identifier node retains its name
// as both its value and token literal.
func TestIdentifierExpression(t *testing.T) {
	input := "foobar"

	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()

	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program has not enough statements. got=%d",
			len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)

	if !ok {
		t.Fatalf("program.Statements[0] is not ast.ExpressionStatement. got=%T",
			program.Statements[0])
	}

	ident, ok := stmt.Expression.(*ast.Identifier)

	if !ok {
		t.Fatalf("exp not *ast.Identifier. got=%T", stmt.Expression)
	}

	if ident.Value != "foobar" {
		t.Errorf("ident.Value not %s. got=%s", "foobar", ident.Value)
	}

	if ident.TokenLiteral() != "foobar" {
		t.Errorf("ident.TokenLiteral not %s. got=%s", "foobar",
			ident.TokenLiteral())
	}
}

// TestIntegerLiteralExpression checks that an integer node retains its numeric
// value and original token text.
func TestIntegerLiteralExpression(t *testing.T) {
	input := "5"

	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()

	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program has not enough statements. got=%d",
			len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)

	if !ok {
		t.Fatalf("program.Statements[0] is not ast.ExpressionStatement. got=%T",
			program.Statements[0])
	}

	literal, ok := stmt.Expression.(*ast.IntegerLiteral)

	if !ok {
		t.Fatalf("exp not *ast.IntegerLiteral. got=%T", stmt.Expression)
	}

	if literal.Value != 5 {
		t.Errorf("literal.Value not %d. got=%d", 5, literal.Value)
	}

	if literal.TokenLiteral() != "5" {
		t.Errorf("literal.TokenLiteral not %s. got=%s", "5",
			literal.TokenLiteral())
	}
}

// TestParsingPrefixExpressions checks the operator and operand nodes for
// logical negation and unary minus.
func TestParsingPrefixExpressions(t *testing.T) {
	prefixTests := []struct {
		input    string
		operator string
		value    any
	}{
		{"!5", "!", 5},
		{"-15", "-", 15},
		{"!foobar", "!", "foobar"},
		{"-foobar", "-", "foobar"},
		{"!true", "!", true},
		{"!false", "!", false},
	}

	for _, tt := range prefixTests {
		l := lexer.New(tt.input)
		p := New(l)
		program := p.ParseProgram()

		checkParserErrors(t, p)

		if len(program.Statements) != 1 {
			t.Fatalf("program.Statements does not contain %d statements. got=%d\n",
				1, len(program.Statements))
		}

		stmt, ok := program.Statements[0].(*ast.ExpressionStatement)

		if !ok {
			t.Fatalf("program.Statements[0] is not ast.ExpressionStatement. got=%T",
				program.Statements[0])
		}

		exp, ok := stmt.Expression.(*ast.PrefixExpression)

		if !ok {
			t.Fatalf("stmt is not ast.PrefixExpression. got=%T", stmt.Expression)
		}

		if exp.Operator != tt.operator {
			t.Fatalf("exp.Operator is not '%s'. got=%s",
				tt.operator, exp.Operator)
		}

		if !testLiteralExpression(t, exp.Right, tt.value) {
			return
		}
	}
}

// TestParsingInfixExpressions checks the operator and operand nodes for
// arithmetic, comparison, and equality expressions.
func TestParsingInfixExpressions(t *testing.T) {
	infixTests := []struct {
		input      string
		leftValue  any
		operator   string
		rightValue any
	}{
		{"5 + 5", 5, "+", 5},
		{"5 - 5", 5, "-", 5},
		{"5 * 5", 5, "*", 5},
		{"5 / 5", 5, "/", 5},
		{"5 > 5", 5, ">", 5},
		{"5 < 5", 5, "<", 5},
		{"5 == 5", 5, "==", 5},
		{"5 != 5", 5, "!=", 5},
		{"foobar + barfoo", "foobar", "+", "barfoo"},
		{"foobar - barfoo", "foobar", "-", "barfoo"},
		{"foobar * barfoo", "foobar", "*", "barfoo"},
		{"foobar / barfoo", "foobar", "/", "barfoo"},
		{"foobar > barfoo", "foobar", ">", "barfoo"},
		{"foobar < barfoo", "foobar", "<", "barfoo"},
		{"foobar == barfoo", "foobar", "==", "barfoo"},
		{"foobar != barfoo", "foobar", "!=", "barfoo"},
		{"true == true", true, "==", true},
		{"true != false", true, "!=", false},
		{"false == false", false, "==", false},
	}

	for _, tt := range infixTests {
		l := lexer.New(tt.input)
		p := New(l)
		program := p.ParseProgram()

		checkParserErrors(t, p)

		if len(program.Statements) != 1 {
			t.Fatalf("program.Statements does not contain %d statements. got=%d\n",
				1, len(program.Statements))
		}

		stmt, ok := program.Statements[0].(*ast.ExpressionStatement)

		if !ok {
			t.Fatalf("program.Statements[0] is not ast.ExpressionStatement. got=%T",
				program.Statements[0])
		}

		if !testInfixExpression(t, stmt.Expression, tt.leftValue,
			tt.operator, tt.rightValue) {
			return
		}
	}
}

// TestOperatorPrecedenceParsing checks expression grouping and associativity
// through the printed AST, including calls and indexing.
func TestOperatorPrecedenceParsing(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{
			"-a * b",
			"((-a) * b)",
		},
		{
			"!-a",
			"(!(-a))",
		},
		{
			"a + b + c",
			"((a + b) + c)",
		},
		{
			"a + b - c",
			"((a + b) - c)",
		},
		{
			"a * b * c",
			"((a * b) * c)",
		},
		{
			"a * b / c",
			"((a * b) / c)",
		},
		{
			"a + b / c",
			"(a + (b / c))",
		},
		{
			"a + b * c + d / e - f",
			"(((a + (b * c)) + (d / e)) - f)",
		},
		{
			"3 + 4\n-5 * 5",
			"(3 + 4)\n((-5) * 5)",
		},
		{
			"5 > 4 == 3 < 4",
			"((5 > 4) == (3 < 4))",
		},
		{
			"5 < 4 != 3 > 4",
			"((5 < 4) != (3 > 4))",
		},
		{
			"3 + 4 * 5 == 3 * 1 + 4 * 5",
			"((3 + (4 * 5)) == ((3 * 1) + (4 * 5)))",
		},
		{
			"true",
			"true",
		},
		{
			"false",
			"false",
		},
		{
			"3 > 5 == false",
			"((3 > 5) == false)",
		},
		{
			"3 < 5 == true",
			"((3 < 5) == true)",
		},
		{
			"1 + (2 + 3) + 4",
			"((1 + (2 + 3)) + 4)",
		},
		{
			"(5 + 5) * 2",
			"((5 + 5) * 2)",
		},
		{
			"2 / (5 + 5)",
			"(2 / (5 + 5))",
		},
		{
			"(5 + 5) * 2 * (5 + 5)",
			"(((5 + 5) * 2) * (5 + 5))",
		},
		{
			"-(5 + 5)",
			"(-(5 + 5))",
		},
		{
			"!(true == true)",
			"(!(true == true))",
		},
		{
			"a + add(b * c) + d",
			"((a + add((b * c))) + d)",
		},
		{
			"add(a, b, 1, 2 * 3, 4 + 5, add(6, 7 * 8))",
			"add(a, b, 1, (2 * 3), (4 + 5), add(6, (7 * 8)))",
		},
		{
			"add(a + b + c * d / f + g)",
			"add((((a + b) + ((c * d) / f)) + g))",
		},
		{
			"a * [1, 2, 3, 4][b * c] * d",
			"((a * ([1, 2, 3, 4][(b * c)])) * d)",
		},
		{
			"add(a * b[2], b[1], 2 * [1, 2][1])",
			"add((a * (b[2])), (b[1]), (2 * ([1, 2][1])))",
		},
	}

	for _, tt := range tests {
		l := lexer.New(tt.input)
		p := New(l)
		program := p.ParseProgram()

		checkParserErrors(t, p)

		actual := program.String()

		if actual != tt.expected {
			t.Errorf("expected=%q, got=%q", tt.expected, actual)
		}
	}
}

// TestBooleanExpression checks that true and false produce boolean nodes with
// the corresponding values.
func TestBooleanExpression(t *testing.T) {
	tests := []struct {
		input           string
		expectedBoolean bool
	}{
		{"true", true},
		{"false", false},
	}

	for _, tt := range tests {
		l := lexer.New(tt.input)
		p := New(l)
		program := p.ParseProgram()

		checkParserErrors(t, p)

		if len(program.Statements) != 1 {
			t.Fatalf("program has not enough statements. got=%d",
				len(program.Statements))
		}

		stmt, ok := program.Statements[0].(*ast.ExpressionStatement)

		if !ok {
			t.Fatalf("program.Statements[0] is not ast.ExpressionStatement. got=%T",
				program.Statements[0])
		}

		boolean, ok := stmt.Expression.(*ast.Boolean)

		if !ok {
			t.Fatalf("exp not *ast.Boolean. got=%T", stmt.Expression)
		}

		if boolean.Value != tt.expectedBoolean {
			t.Errorf("boolean.Value not %t. got=%t", tt.expectedBoolean,
				boolean.Value)
		}
	}
}

// TestNullExpression checks that null produces a null AST node.
func TestNullExpression(t *testing.T) {
	input := "null"

	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()

	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program has not enough statements. got=%d",
			len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)

	if !ok {
		t.Fatalf("program.Statements[0] is not ast.ExpressionStatement. got=%T",
			program.Statements[0])
	}

	if _, ok := stmt.Expression.(*ast.Null); !ok {
		t.Fatalf("exp not *ast.Null. got=%T", stmt.Expression)
	}
}

// TestIfExpression checks the condition and consequence nodes of an if
// expression and verifies that its alternative is absent.
func TestIfExpression(t *testing.T) {
	input := `if (x < y) { x }`

	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program.Body does not contain %d statements. got=%d\n",
			1, len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)

	if !ok {
		t.Fatalf("program.Statements[0] is not ast.ExpressionStatement. got=%T",
			program.Statements[0])
	}

	exp, ok := stmt.Expression.(*ast.IfExpression)

	if !ok {
		t.Fatalf("stmt.Expression is not ast.IfExpression. got=%T",
			stmt.Expression)
	}

	if !testInfixExpression(t, exp.Condition, "x", "<", "y") {
		return
	}

	if len(exp.Consequence.Statements) != 1 {
		t.Errorf("consequence is not 1 statements. got=%d\n",
			len(exp.Consequence.Statements))
	}

	consequence, ok := exp.Consequence.Statements[0].(*ast.ExpressionStatement)

	if !ok {
		t.Fatalf("Statements[0] is not ast.ExpressionStatement. got=%T",
			exp.Consequence.Statements[0])
	}

	if !testIdentifier(t, consequence.Expression, "x") {
		return
	}

	if exp.Alternative != nil {
		t.Errorf("exp.Alternative.Statements was not nil. got=%+v", exp.Alternative)
	}
}

// TestIfElseExpression checks the condition and the contents of both branches
// in an if-else expression.
func TestIfElseExpression(t *testing.T) {
	input := `if (x < y) { x } else { y }`

	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()

	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program.Body does not contain %d statements. got=%d\n",
			1, len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)

	if !ok {
		t.Fatalf("program.Statements[0] is not ast.ExpressionStatement. got=%T",
			program.Statements[0])
	}

	exp, ok := stmt.Expression.(*ast.IfExpression)

	if !ok {
		t.Fatalf("stmt.Expression is not ast.IfExpression. got=%T", stmt.Expression)
	}

	if !testInfixExpression(t, exp.Condition, "x", "<", "y") {
		return
	}

	if len(exp.Consequence.Statements) != 1 {
		t.Errorf("consequence is not 1 statements. got=%d\n",
			len(exp.Consequence.Statements))
	}

	consequence, ok := exp.Consequence.Statements[0].(*ast.ExpressionStatement)

	if !ok {
		t.Fatalf("Statements[0] is not ast.ExpressionStatement. got=%T",
			exp.Consequence.Statements[0])
	}

	if !testIdentifier(t, consequence.Expression, "x") {
		return
	}

	if len(exp.Alternative.Statements) != 1 {
		t.Errorf("exp.Alternative.Statements does not contain 1 statements. got=%d\n",
			len(exp.Alternative.Statements))
	}

	alternative, ok := exp.Alternative.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("Statements[0] is not ast.ExpressionStatement. got=%T",
			exp.Alternative.Statements[0])
	}

	if !testIdentifier(t, alternative.Expression, "y") {
		return
	}
}

// TestFunctionLiteralParsing checks that a function literal keeps its two
// parameter names and infix body expression in the AST.
func TestFunctionLiteralParsing(t *testing.T) {
	input := `fn(x, y) { x + y }`
	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()

	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program.Body does not contain %d statements. got=%d\n",
			1, len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)

	if !ok {
		t.Fatalf("program.Statements[0] is not ast.ExpressionStatement. got=%T",
			program.Statements[0])
	}

	function, ok := stmt.Expression.(*ast.FunctionLiteral)

	if !ok {
		t.Fatalf("stmt.Expression is not ast.FunctionLiteral. got=%T",
			stmt.Expression)
	}

	if len(function.Parameters) != 2 {
		t.Fatalf("function literal parameters wrong. want 2, got=%d\n",
			len(function.Parameters))
	}

	testLiteralExpression(t, function.Parameters[0].Name, "x")
	testLiteralExpression(t, function.Parameters[1].Name, "y")

	if len(function.Body.Statements) != 1 {
		t.Fatalf("function.Body.Statements has not 1 statements. got=%d\n",
			len(function.Body.Statements))
	}

	bodyStmt, ok := function.Body.Statements[0].(*ast.ExpressionStatement)

	if !ok {
		t.Fatalf("function body stmt is not ast.ExpressionStatement. got=%T",
			function.Body.Statements[0])
	}

	testInfixExpression(t, bodyStmt.Expression, "x", "+", "y")
}

// TestFunctionParameterParsing checks parameter names and order in empty,
// single-parameter, and multi-parameter lists.
func TestFunctionParameterParsing(t *testing.T) {
	tests := []struct {
		input          string
		expectedParams []string
	}{
		{input: "fn() {}", expectedParams: []string{}},
		{input: "fn(x) {}", expectedParams: []string{"x"}},
		{input: "fn(x, y, z) {}", expectedParams: []string{"x", "y", "z"}},
	}

	for _, tt := range tests {
		l := lexer.New(tt.input)
		p := New(l)
		program := p.ParseProgram()

		checkParserErrors(t, p)

		stmt := program.Statements[0].(*ast.ExpressionStatement)
		function := stmt.Expression.(*ast.FunctionLiteral)

		if len(function.Parameters) != len(tt.expectedParams) {
			t.Errorf("length parameters wrong. want %d, got=%d\n",
				len(tt.expectedParams), len(function.Parameters))
		}

		for i, ident := range tt.expectedParams {
			testLiteralExpression(t, function.Parameters[i].Name, ident)
		}
	}
}

// TestReturnInFinallyRejectsReturnsWithinTheSameFunction checks the cleanup block's scope.
func TestReturnInFinallyRejectsReturnsWithinTheSameFunction(t *testing.T) {
	for _, tc := range []struct{ source, position string }{
		{"try {} finally {\n  return 1\n}", "cleanup.monkey:2:3"},
		{"try {} finally {\n  if (true) { return 1 }\n}", "cleanup.monkey:2:15"},
		{"try {} finally {\n  try {} catch { return 1 }\n}", "cleanup.monkey:2:18"},
		{"try {} finally {\n  fn() { return 1 }\n  return 2\n}", "cleanup.monkey:3:3"},
		{"try {} finally {\n  fn() { try {} finally { return 1 } }\n}", "cleanup.monkey:2:27"},
	} {
		p := New(lexer.NewSource(tc.source, "cleanup.monkey"))
		p.ParseProgram()
		want := tc.position + ": SyntaxError: return is not allowed inside a finally block"
		if got := p.Errors(); len(got) != 1 || got[0] != want {
			t.Errorf("parsing %q gave %v; expected %s", tc.source, got, want)
		}
	}

	p := New(lexer.New("fn() { try {} finally {}\nreturn 1 }"))
	p.ParseProgram()
	checkParserErrors(t, p)
}

// TestFunctionParameterDefaultsParsing checks that required parameters have
// no default node and that default expressions appear in the AST and signature.
func TestFunctionParameterDefaultsParsing(t *testing.T) {
	p := New(lexer.New(`fn(str, depth = 512, limit = depth + 1) { limit }`))
	program := p.ParseProgram()
	checkParserErrors(t, p)
	fn := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.FunctionLiteral)
	if len(fn.Parameters) != 3 || fn.Parameters[0].Default != nil {
		t.Fatalf("expected three parameters with the first required, got %v", fn.Parameters)
	}
	testLiteralExpression(t, fn.Parameters[1].Default, 512)
	testInfixExpression(t, fn.Parameters[2].Default, "depth", "+", 1)
	if want := "fn(str, depth = 512, limit = (depth + 1))"; !strings.HasPrefix(fn.String(), want) {
		t.Fatalf("expected function signature %q, got %q", want, fn.String())
	}
}

// TestInvalidFunctionParameterDefaults checks diagnostics for a missing default
// expression and a required parameter following an optional one.
func TestInvalidFunctionParameterDefaults(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`fn(x = 1, y) {}`, `test.monkey:1:11: SyntaxError: required parameter "y" cannot follow a parameter with a default`},
		{`fn(x = ) {}`, `test.monkey:1:8: SyntaxError: expected a default expression for parameter "x"`},
	} {
		p := New(lexer.NewSource(tc.source, "test.monkey"))
		p.ParseProgram()
		if errors := p.Errors(); len(errors) != 1 || errors[0] != tc.want {
			t.Errorf("parsing %q gave %v; expected %s", tc.source, errors, tc.want)
		}
	}
}

// TestCallExpressionParsing checks the callee and the order and structure of
// literal and infix arguments.
func TestCallExpressionParsing(t *testing.T) {
	input := "add(1, 2 * 3, 4 + 5)"
	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()

	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program.Statements does not contain %d statements. got=%d\n",
			1, len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)

	if !ok {
		t.Fatalf("stmt is not ast.ExpressionStatement. got=%T",
			program.Statements[0])
	}

	exp, ok := stmt.Expression.(*ast.CallExpression)

	if !ok {
		t.Fatalf("stmt.Expression is not ast.CallExpression. got=%T",
			stmt.Expression)
	}

	if !testIdentifier(t, exp.Function, "add") {
		return
	}

	if len(exp.Arguments) != 3 {
		t.Fatalf("wrong length of arguments. got=%d", len(exp.Arguments))
	}

	testLiteralExpression(t, exp.Arguments[0], 1)
	testInfixExpression(t, exp.Arguments[1], 2, "*", 3)
	testInfixExpression(t, exp.Arguments[2], 4, "+", 5)
}

// TestStringLiteralExpression checks that a quoted string produces a string
// literal node whose value excludes the delimiters.
func TestStringLiteralExpression(t *testing.T) {
	input := `"hello world"`
	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()

	checkParserErrors(t, p)

	stmt := program.Statements[0].(*ast.ExpressionStatement)
	literal, ok := stmt.Expression.(*ast.StringLiteral)

	if !ok {
		t.Fatalf("exp not *ast.StringLiteral. got=%T", stmt.Expression)
	}

	if literal.Value != "hello world" {
		t.Errorf("literal.Value not %q. got=%q", "hello world", literal.Value)
	}
}

// TestParsingArrayLiterals checks that literal and infix elements appear in
// source order in the array AST node.
func TestParsingArrayLiterals(t *testing.T) {
	input := "[1, 2 * 2, 3 + 3]"
	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()

	checkParserErrors(t, p)

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	array, ok := stmt.Expression.(*ast.ArrayLiteral)

	if !ok {
		t.Fatalf("exp not ast.ArrayLiteral. got=%T", stmt.Expression)
	}

	if len(array.Elements) != 3 {
		t.Fatalf("len(array.Elements) not 3. got=%d", len(array.Elements))
	}

	testIntegerLiteral(t, array.Elements[0], 1)
	testInfixExpression(t, array.Elements[1], 2, "*", 2)
	testInfixExpression(t, array.Elements[2], 3, "+", 3)
}

// TestParsingIndexExpressions checks that an index node retains the target
// identifier and the infix subscript expression.
func TestParsingIndexExpressions(t *testing.T) {
	input := "myArray[1 + 1]"
	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()

	checkParserErrors(t, p)

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	indexExp, ok := stmt.Expression.(*ast.IndexExpression)

	if !ok {
		t.Fatalf("exp not *ast.IndexExpression. got=%T", stmt.Expression)
	}

	if !testIdentifier(t, indexExp.Left, "myArray") {
		return
	}

	if !testInfixExpression(t, indexExp.Index, 1, "+", 1) {
		return
	}
}

// TestParsingHashLiteralsStringKeys checks that each string key is paired with
// the expected integer literal in the hash AST node.
func TestParsingHashLiteralsStringKeys(t *testing.T) {
	input := `{"one": 1, "two": 2, "three": 3}`
	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()

	checkParserErrors(t, p)

	stmt := program.Statements[0].(*ast.ExpressionStatement)
	hash, ok := stmt.Expression.(*ast.HashLiteral)

	if !ok {
		t.Fatalf("exp is not ast.HashLiteral. got=%T", stmt.Expression)
	}

	expected := []string{"one", "two", "three"}
	if len(hash.Pairs) != len(expected) {
		t.Fatalf("hash.Pairs has wrong length. got=%d", len(hash.Pairs))
	}

	for i, entry := range hash.Pairs {
		literal, ok := entry.Key.(*ast.StringLiteral)
		if !ok || literal.Value != expected[i] {
			t.Errorf("key %d = %v, want string literal %q", i, entry.Key, expected[i])
		}
		testIntegerLiteral(t, entry.Value, int64(i+1))
	}
}

// TestParsingEmptyHashLiteral checks that empty braces produce a hash node
// with no key-value pairs.
func TestParsingEmptyHashLiteral(t *testing.T) {
	input := "{}"
	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()

	checkParserErrors(t, p)

	stmt := program.Statements[0].(*ast.ExpressionStatement)
	hash, ok := stmt.Expression.(*ast.HashLiteral)

	if !ok {
		t.Fatalf("exp is not ast.HashLiteral. got=%T", stmt.Expression)
	}

	if len(hash.Pairs) != 0 {
		t.Errorf("hash.Pairs has wrong length. got=%d", len(hash.Pairs))
	}
}

// TestParsingHashLiteralsWithExpressions checks that each string key retains
// its corresponding infix value expression in the AST.
func TestParsingHashLiteralsWithExpressions(t *testing.T) {
	input := `{"one": 0 + 1, "two": 10 - 8, "three": 15 / 5}`
	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()

	checkParserErrors(t, p)

	stmt := program.Statements[0].(*ast.ExpressionStatement)
	hash, ok := stmt.Expression.(*ast.HashLiteral)

	if !ok {
		t.Fatalf("exp is not ast.HashLiteral. got=%T", stmt.Expression)
	}

	if len(hash.Pairs) != 3 {
		t.Errorf("hash.Pairs has wrong length. got=%d", len(hash.Pairs))
	}

	tests := map[string]func(ast.Expression){
		"one": func(e ast.Expression) {
			testInfixExpression(t, e, 0, "+", 1)
		},
		"two": func(e ast.Expression) {
			testInfixExpression(t, e, 10, "-", 8)
		},
		"three": func(e ast.Expression) {
			testInfixExpression(t, e, 15, "/", 5)
		},
	}

	for _, entry := range hash.Pairs {
		literal, ok := entry.Key.(*ast.StringLiteral)

		if !ok {
			t.Errorf("key is not ast.StringLiteral. got=%T", entry.Key)
			continue
		}

		testFunc, ok := tests[literal.String()]

		if !ok {
			t.Errorf("No test function for key %q found", literal.String())
			continue
		}

		testFunc(entry.Value)
	}
}

func testComment(t *testing.T, s ast.Statement, expected string) bool {
	comment, ok := s.(*ast.Comment)

	if !ok {
		t.Errorf("s not *ast.Comment. got=%T", s)
		return false
	}

	if comment.Value != expected {
		t.Errorf("comment.Value not '%s'. got=%s", expected, comment.Value)
		return false
	}

	return true
}

func testInfixExpression(t *testing.T, exp ast.Expression, left any,
	operator string, right any) bool {

	opExp, ok := exp.(*ast.InfixExpression)

	if !ok {
		t.Errorf("exp is not ast.OperatorExpression. got=%T(%s)", exp, exp)
		return false
	}

	if !testLiteralExpression(t, opExp.Left, left) {
		return false
	}

	if opExp.Operator != operator {
		t.Errorf("exp.Operator is not '%s'. got=%q", operator, opExp.Operator)
		return false
	}

	if !testLiteralExpression(t, opExp.Right, right) {
		return false
	}

	return true
}

func testLiteralExpression(
	t *testing.T,
	exp ast.Expression,
	expected any,
) bool {
	switch v := expected.(type) {
	case int:
		return testIntegerLiteral(t, exp, int64(v))
	case int64:
		return testIntegerLiteral(t, exp, v)
	case string:
		return testIdentifier(t, exp, v)
	case bool:
		return testBooleanLiteral(t, exp, v)
	}

	t.Errorf("type of exp not handled. got=%T", exp)

	return false
}

func testIntegerLiteral(t *testing.T, il ast.Expression, value int64) bool {
	integ, ok := il.(*ast.IntegerLiteral)

	if !ok {
		t.Errorf("il not *ast.IntegerLiteral. got=%T", il)
		return false
	}

	if integ.Value != value {
		t.Errorf("integ.Value not %d. got=%d", value, integ.Value)
		return false
	}

	if integ.TokenLiteral() != fmt.Sprintf("%d", value) {
		t.Errorf("integ.TokenLiteral not %d. got=%s", value,
			integ.TokenLiteral())

		return false
	}

	return true
}

func testIdentifier(t *testing.T, exp ast.Expression, value string) bool {
	ident, ok := exp.(*ast.Identifier)

	if !ok {
		t.Errorf("exp not *ast.Identifier. got=%T", exp)
		return false
	}

	if ident.Value != value {
		t.Errorf("ident.Value not %s. got=%s", value, ident.Value)
		return false
	}

	if ident.TokenLiteral() != value {
		t.Errorf("ident.TokenLiteral not %s. got=%s", value,
			ident.TokenLiteral())

		return false
	}

	return true
}

func testBooleanLiteral(t *testing.T, exp ast.Expression, value bool) bool {
	bo, ok := exp.(*ast.Boolean)

	if !ok {
		t.Errorf("exp not *ast.Boolean. got=%T", exp)
		return false
	}

	if bo.Value != value {
		t.Errorf("bo.Value not %t. got=%t", value, bo.Value)
		return false
	}

	if bo.TokenLiteral() != fmt.Sprintf("%t", value) {
		t.Errorf("bo.TokenLiteral not %t. got=%s",
			value, bo.TokenLiteral())

		return false
	}

	return true
}

func checkParserErrors(t *testing.T, p *Parser) {
	errors := p.Errors()

	if len(errors) == 0 {
		return
	}

	t.Errorf("parser has %d errors", len(errors))

	for _, msg := range errors {
		t.Errorf("parser error: %q", msg)
	}

	t.FailNow()
}

// TestNewlineSyntax checks statement boundaries and line continuations.
func TestNewlineSyntax(t *testing.T) {
	for _, input := range []string{
		"# start\r\nx = 1 +\r\n  2 # computed\r\ny = x\r\n[1]",
		"f = fn(\n  x,\n  y = 2,\n) {\n  return x + y\n}\nf(\n  1,\n)",
		"values = [\n  1,\n]\nsettings = {\n  \"values\": values,\n}",
		"if (true) { 1 } else { 2 }\ntry {} catch (err) {} finally {}",
		"x = \"a;b\" # semicolon; here is not syntax\n",
	} {
		p := New(lexer.New(input))
		p.ParseProgram()
		checkParserErrors(t, p)
	}

	p := New(lexer.New("value = fn() { 1 }\n(2)\n[3]\n[4]"))
	program := p.ParseProgram()
	checkParserErrors(t, p)
	if len(program.Statements) != 4 {
		t.Fatalf("expected four separate statements, got %d", len(program.Statements))
	}
}

// TestInvalidStatementSeparators checks that explicit semicolons and misplaced newlines are rejected.
func TestInvalidStatementSeparators(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"x = 1;\ny = 2", "sample.monkey:1:6: LexicalError: semicolons are not allowed"},
		{"x = 1 y = 2", "expected a newline between statements"},
		{"f(\n  1\n)", `expected ")", got a newline`},
		{"if (true) { 1 }\nelse { 2 }", `expected an expression, got "else"`},
		{"try {}\ncatch {}", "expected 'catch' or 'finally' after try block, got a newline"},
	} {
		p := New(lexer.NewSource(tc.input, "sample.monkey"))
		p.ParseProgram()
		if got := strings.Join(p.Errors(), "\n"); !strings.Contains(got, tc.want) {
			t.Errorf("parsing %q gave %q; expected %q", tc.input, got, tc.want)
		}
	}
}

func TestRestParameter(t *testing.T) {
	for _, tc := range []struct {
		source, signature string
		count             int
	}{
		{"fn(...args) {}", "fn(...args)", 1},
		{"fn(x, y = 2, ...\n  args,\n) {}", "fn(x, y = 2, ...args)", 3},
	} {
		p := New(lexer.New(tc.source))
		program := p.ParseProgram()
		checkParserErrors(t, p)
		fn := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.FunctionLiteral)
		if len(fn.Parameters) != tc.count {
			t.Fatalf("%q: got %d parameters, want %d", tc.source, len(fn.Parameters), tc.count)
		}
		for i, param := range fn.Parameters {
			if param.Rest != (i == tc.count-1) {
				t.Errorf("%q: unexpected Rest=%t for parameter %d", tc.source, param.Rest, i)
			}
		}
		rest := fn.Parameters[tc.count-1]
		testLiteralExpression(t, rest.Name, "args")
		if rest.Default != nil || fn.String() != tc.signature+" " {
			t.Errorf("unexpected rest default or signature: default=%v, fn=%q", rest.Default, fn.String())
		}
	}
}

func TestSpreadInExpressionLists(t *testing.T) {
	for _, source := range []string{"[...head, 1, ...\n  tail + extra,\n]", "f(...head, 1, ...\n  tail + extra,\n)"} {
		p := New(lexer.New(source))
		program := p.ParseProgram()
		checkParserErrors(t, p)
		var list []ast.Expression
		switch exp := program.Statements[0].(*ast.ExpressionStatement).Expression.(type) {
		case *ast.ArrayLiteral:
			list = exp.Elements
		case *ast.CallExpression:
			list = exp.Arguments
		default:
			t.Fatalf("%q: unexpected expression %T", source, exp)
		}
		if len(list) != 3 {
			t.Fatalf("%q: got %d elements, want 3", source, len(list))
		}
		testLiteralExpression(t, requireSpread(t, list[0]).Value, "head")
		testLiteralExpression(t, list[1], 1)
		tail := requireSpread(t, list[2])
		testInfixExpression(t, tail.Value, "tail", "+", "extra")
		if tail.Position().Line != 1 || tail.Value.Position().Line != 2 {
			t.Errorf("unexpected ellipsis or operand position: %s, %s", tail.Position(), tail.Value.Position())
		}
	}
}

func TestHashSpreadPreservesEntryOrder(t *testing.T) {
	p := New(lexer.New("{\"key\": 1, ...\n  first, \"key\": 2, ...second,\n}"))
	program := p.ParseProgram()
	checkParserErrors(t, p)
	hash := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.HashLiteral)
	if len(hash.Pairs) != 4 {
		t.Fatalf("got %d entries, want 4", len(hash.Pairs))
	}
	for i, entry := range hash.Pairs {
		if i%2 == 0 {
			if key, ok := entry.Key.(*ast.StringLiteral); !ok || key.Value != "key" {
				t.Errorf("entry %d: expected string key, got %v", i, entry.Key)
			}
			testLiteralExpression(t, entry.Value, i/2+1)
		} else if entry.Key != nil {
			t.Errorf("entry %d: spread key must be nil, got %v", i, entry.Key)
		} else {
			testLiteralExpression(t, requireSpread(t, entry.Value).Value, []string{"first", "second"}[i/2])
		}
	}
	if want := "{key:1, ...first, key:2, ...second}"; hash.String() != want {
		t.Errorf("hash.String() = %q, want %q", hash.String(), want)
	}
}

func requireSpread(t *testing.T, exp ast.Expression) *ast.SpreadExpression {
	t.Helper()
	spread, ok := exp.(*ast.SpreadExpression)
	if !ok || spread.Token.Type != token.ELLIPSIS || spread.TokenLiteral() != "..." {
		t.Fatalf("expected a spread expression with an ellipsis token, got %#v", exp)
	}
	return spread
}

func TestInvalidRestAndSpread(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`fn(...args, x) {}`, `rest parameter must be last`},
		{`fn(...args, ...more) {}`, `rest parameter must be last`},
		{`fn(...args = []) {}`, `rest parameter "args" cannot have a default`},
		{`fn(...1) {}`, `expected an identifier`},
		{`...args`, `expected an expression, got "..."`},
		{`x = ...args`, `expected an expression, got "..."`},
		{`xs[...args]`, `expected an expression, got "..."`},
		{`f((...args))`, `expected an expression, got "..."`},
		{`[1 + ...args]`, `expected an expression, got "..."`},
		{`{"key": ...args}`, `expected an expression, got "..."`},
		{`{...args: 1}`, `expected ",", got ":"`},
		{`[...]`, `expected an expression, got "]"`},
		{"[...args\n]", `expected "]", got a newline`},
		{"f(...args\n)", `expected ")", got a newline`},
		{"{...args\n}", `expected ",", got a newline`},
		{"fn(...args\n) {}", `expected ")", got a newline`},
	} {
		p := New(lexer.New(tc.source))
		p.ParseProgram()
		if got := strings.Join(p.Errors(), "\n"); !strings.Contains(got, tc.want) {
			t.Errorf("parsing %q gave %q; expected %q", tc.source, got, tc.want)
		}
	}
}
