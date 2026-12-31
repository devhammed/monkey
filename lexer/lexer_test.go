package lexer

import (
	"monkey/token"
	"testing"
)

// TestNextToken checks the sequence of token types and literals for a sample
// Monkey program, including a comment, escaped strings, and the EOF token.
func TestNextToken(t *testing.T) {
	input := `
	# this is a comment
five = 5
ten = 10
add = fn(x, y) {
x + y
}
result = add(five, ten)
!-/*5
5 < 10 > 5

if (5 < 10) {
return true
} else {
return false
}

10 == 10
10 != 9

"foobar"
"foo bar"
"foo \"bar\""
"foo \n bar"
"foo \t bar"

[1, 2]

{"foo": "bar"}
`
	tests := []struct {
		expectedType    token.Type
		expectedLiteral string
	}{
		{token.HASH, " this is a comment"},
		{token.IDENT, "five"},
		{token.ASSIGN, "="},
		{token.INT, "5"},
		{token.NEWLINE, "\n"},
		{token.IDENT, "ten"},
		{token.ASSIGN, "="},
		{token.INT, "10"},
		{token.NEWLINE, "\n"},
		{token.IDENT, "add"},
		{token.ASSIGN, "="},
		{token.FUNCTION, "fn"},
		{token.LPAREN, "("},
		{token.IDENT, "x"},
		{token.COMMA, ","},
		{token.IDENT, "y"},
		{token.RPAREN, ")"},
		{token.LBRACE, "{"},
		{token.IDENT, "x"},
		{token.PLUS, "+"},
		{token.IDENT, "y"},
		{token.NEWLINE, "\n"},
		{token.RBRACE, "}"},
		{token.NEWLINE, "\n"},
		{token.IDENT, "result"},
		{token.ASSIGN, "="},
		{token.IDENT, "add"},
		{token.LPAREN, "("},
		{token.IDENT, "five"},
		{token.COMMA, ","},
		{token.IDENT, "ten"},
		{token.RPAREN, ")"},
		{token.NEWLINE, "\n"},
		{token.BANG, "!"},
		{token.MINUS, "-"},
		{token.SLASH, "/"},
		{token.ASTERISK, "*"},
		{token.INT, "5"},
		{token.NEWLINE, "\n"},
		{token.INT, "5"},
		{token.LT, "<"},
		{token.INT, "10"},
		{token.GT, ">"},
		{token.INT, "5"},
		{token.NEWLINE, "\n"},
		{token.IF, "if"},
		{token.LPAREN, "("},
		{token.INT, "5"},
		{token.LT, "<"},
		{token.INT, "10"},
		{token.RPAREN, ")"},
		{token.LBRACE, "{"},
		{token.RETURN, "return"},
		{token.TRUE, "true"},
		{token.NEWLINE, "\n"},
		{token.RBRACE, "}"},
		{token.ELSE, "else"},
		{token.LBRACE, "{"},
		{token.RETURN, "return"},
		{token.FALSE, "false"},
		{token.NEWLINE, "\n"},
		{token.RBRACE, "}"},
		{token.NEWLINE, "\n"},
		{token.INT, "10"},
		{token.EQ, "=="},
		{token.INT, "10"},
		{token.NEWLINE, "\n"},
		{token.INT, "10"},
		{token.NOTEQ, "!="},
		{token.INT, "9"},
		{token.NEWLINE, "\n"},
		{token.STRING, "foobar"},
		{token.NEWLINE, "\n"},
		{token.STRING, "foo bar"},
		{token.NEWLINE, "\n"},
		{token.STRING, "foo \"bar\""},
		{token.NEWLINE, "\n"},
		{token.STRING, "foo \n bar"},
		{token.NEWLINE, "\n"},
		{token.STRING, "foo \t bar"},
		{token.NEWLINE, "\n"},
		{token.LBRACKET, "["},
		{token.INT, "1"},
		{token.COMMA, ","},
		{token.INT, "2"},
		{token.RBRACKET, "]"},
		{token.NEWLINE, "\n"},
		{token.LBRACE, "{"},
		{token.STRING, "foo"},
		{token.COLON, ":"},
		{token.STRING, "bar"},
		{token.RBRACE, "}"},
		{token.NEWLINE, "\n"},
		{token.EOF, ""},
	}

	l := New(input)

	for i, tt := range tests {
		tok := l.NextToken()

		if tok.Type != tt.expectedType {
			t.Fatalf("tests[%d] - tokentype wrong. expected=%q, got=%q",
				i, tt.expectedType, tok.Type)
		}

		if tok.Literal != tt.expectedLiteral {
			t.Fatalf("tests[%d] - literal wrong. expected=%q, got=%q",
				i, tt.expectedLiteral, tok.Literal)
		}
	}
}

func TestEllipsis(t *testing.T) {
	l := NewSource("obj.key 1.5...\r\nargs\n..", "spread.monkey")
	for _, want := range []struct {
		kind         token.Type
		literal      string
		line, column int
	}{
		{token.IDENT, "obj", 1, 1},
		{token.DOT, ".", 1, 4},
		{token.IDENT, "key", 1, 5},
		{token.FLOAT, "1.5", 1, 9},
		{token.ELLIPSIS, "...", 1, 12},
		{token.IDENT, "args", 2, 1},
		{token.NEWLINE, "\n", 2, 5},
		{token.DOT, ".", 3, 1},
		{token.DOT, ".", 3, 2},
		{token.EOF, "", 3, 3},
	} {
		expected := token.Token{Type: want.kind, Literal: want.literal, Position: token.Position{File: "spread.monkey", Line: want.line, Column: want.column}}
		if got := l.NextToken(); got != expected {
			t.Fatalf("got %+v, want %+v", got, expected)
		}
	}
}
