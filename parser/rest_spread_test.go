package parser

import (
	"monkey/ast"
	"monkey/lexer"
	"monkey/token"
	"strings"
	"testing"
)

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
