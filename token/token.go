// Package token defines the lexical tokens and source positions used by Monkey.
package token

import "fmt"

// Type identifies a lexical token category.
type Type string

const (
	// ILLEGAL marks unrecognized input or a malformed token.
	ILLEGAL Type = "ILLEGAL"

	// EOF marks the end of input.
	EOF Type = "EOF"

	// IDENT identifies a name that is not a reserved keyword.
	IDENT Type = "IDENT"

	// INT identifies an integer literal.
	INT Type = "INT"

	// FLOAT identifies a floating-point literal.
	FLOAT Type = "FLOAT"

	// ASSIGN is the token for =, used in assignments and parameter defaults.
	ASSIGN Type = "="

	// PLUS is the token for +.
	PLUS Type = "+"

	// MINUS is the token for -, used for subtraction and unary negation.
	MINUS Type = "-"

	// BANG is the token for the logical negation operator !.
	BANG Type = "!"

	// ASTERISK is the token for the multiplication operator *.
	ASTERISK Type = "*"

	// SLASH is the token for the division operator /.
	SLASH Type = "/"

	// LT is the token for the less-than operator <.
	LT Type = "<"

	// GT is the token for the greater-than operator >.
	GT Type = ">"

	// EQ is the token for the equality operator ==.
	EQ Type = "=="

	// NOTEQ is the token for the inequality operator !=.
	NOTEQ Type = "!="

	// COMMA is the token for a comma.
	COMMA Type = ","

	// NEWLINE marks a line break that can terminate a statement.
	NEWLINE Type = "NEWLINE"

	// LPAREN is the token for an opening parenthesis.
	LPAREN Type = "("

	// RPAREN is the token for a closing parenthesis.
	RPAREN Type = ")"

	// LBRACE is the token for an opening brace.
	LBRACE Type = "{"

	// RBRACE is the token for a closing brace.
	RBRACE Type = "}"

	// FUNCTION is the token for the fn keyword.
	FUNCTION Type = "FUNCTION"

	// TRUE is the token for the boolean literal true.
	TRUE Type = "TRUE"

	// FALSE is the token for the boolean literal false.
	FALSE Type = "FALSE"

	// NULL is the token for the null literal.
	NULL Type = "NULL"

	// IF is the token for the if keyword.
	IF Type = "IF"

	// ELSE is the token for the else keyword.
	ELSE Type = "ELSE"

	// RETURN is the token for the return keyword.
	RETURN Type = "RETURN"

	// TRY is the token for the try keyword.
	TRY Type = "TRY"

	// CATCH is the token for the catch keyword.
	CATCH Type = "CATCH"

	// FINALLY is the token for the finally keyword.
	FINALLY Type = "FINALLY"

	// THROW is the token for the throw keyword.
	THROW Type = "THROW"

	// DEL is the token for the del keyword.
	DEL Type = "DEL"

	// STRING identifies a string literal.
	STRING Type = "STRING"

	// LBRACKET is the token for an opening square bracket.
	LBRACKET Type = "["

	// RBRACKET is the token for a closing square bracket.
	RBRACKET Type = "]"

	// COLON is the token for a colon.
	COLON Type = ":"

	// HASH identifies a line comment introduced by #.
	HASH Type = "#"

	// DOT is the token for a period, used in selectors.
	DOT Type = "."

	// ELLIPSIS is the token for ..., used for rest parameters and spread entries.
	ELLIPSIS Type = "..."
)

// Position identifies a source location. Lines and columns start at 1.
type Position struct {
	// File is the source name, or empty when no name is available.
	File string
	// Line is the one-based line number.
	Line int
	// Column is the one-based column number.
	Column int
}

// String formats the position as file:line:column, or line:column if File is empty.
func (p Position) String() string {
	if p.File != "" {
		return fmt.Sprintf("%s:%d:%d", p.File, p.Line, p.Column)
	}
	return fmt.Sprintf("%d:%d", p.Line, p.Column)
}

// Token represents a lexical item, end of input, or a lexical error.
type Token struct {
	// Type identifies the token's category.
	Type Type
	// Literal holds the token text. String tokens hold decoded content,
	// and comment tokens omit the leading # and line ending.
	Literal string
	// Position marks where the token starts in the source.
	Position Position
	// LexError holds a lexer diagnostic, if one was provided for an illegal token.
	LexError string
	// Incomplete reports whether input ended before the token's closing delimiter.
	Incomplete bool
}

// keywords maps exact reserved spellings to their token types. Other spellings
// are classified as identifiers by LookupIdent.
var keywords = map[string]Type{
	"fn":      FUNCTION,
	"true":    TRUE,
	"false":   FALSE,
	"null":    NULL,
	"if":      IF,
	"else":    ELSE,
	"return":  RETURN,
	"try":     TRY,
	"catch":   CATCH,
	"finally": FINALLY,
	"throw":   THROW,
	"del":     DEL,
}

// LookupIdent returns the token type for a reserved keyword, or IDENT otherwise.
func LookupIdent(ident string) Type {
	if tok, ok := keywords[ident]; ok {
		return tok
	}

	return IDENT
}
