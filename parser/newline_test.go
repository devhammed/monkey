package parser

import (
	"monkey/lexer"
	"strings"
	"testing"
)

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
