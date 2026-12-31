package lexer

import (
	"bytes"
	"fmt"
	"monkey/token"
	"strings"
	"unicode/utf8"
)

// Lexer is a source code lexing struct
type Lexer struct {
	input        string
	position     int
	readPosition int
	ch           byte
	location     token.Position
}

// New creates a new instance of Lexer
func New(input string) *Lexer {
	return NewSource(input, "")
}

// NewSource creates a lexer that records the source name on every token.
func NewSource(input, file string) *Lexer {
	l := &Lexer{input: input, location: token.Position{File: file, Line: 1, Column: 1}}
	l.readChar()

	return l
}

func (l *Lexer) newToken(tokenType token.Type) token.Token {
	return token.Token{Type: tokenType, Literal: string(l.ch)}
}

// NextToken returns the next character in source code stream
func (l *Lexer) NextToken() (tok token.Token) {
	l.skipWhitespace()
	start := l.location
	defer func() { tok.Position = start }()

	switch l.ch {
	case '#':
		tok.Type = token.HASH
		tok.Literal = l.readLine()
		return tok
	case '.':
		tok = l.newToken(token.DOT)
	case '=':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			tok = token.Token{Type: token.EQ, Literal: string(ch) + string(l.ch)}
		} else {
			tok = l.newToken(token.ASSIGN)
		}
	case '+':
		tok = l.newToken(token.PLUS)
	case '-':
		tok = l.newToken(token.MINUS)
	case '!':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			tok = token.Token{Type: token.NOTEQ, Literal: string(ch) + string(l.ch)}
		} else {
			tok = l.newToken(token.BANG)
		}
	case '/':
		tok = l.newToken(token.SLASH)
	case '*':
		tok = l.newToken(token.ASTERISK)
	case '<':
		tok = l.newToken(token.LT)
	case '>':
		tok = l.newToken(token.GT)
	case ';':
		tok = l.newToken(token.SEMICOLON)
	case ',':
		tok = l.newToken(token.COMMA)
	case '(':
		tok = l.newToken(token.LPAREN)
	case ')':
		tok = l.newToken(token.RPAREN)
	case '{':
		tok = l.newToken(token.LBRACE)
	case '}':
		tok = l.newToken(token.RBRACE)
	case '[':
		tok = l.newToken(token.LBRACKET)
	case ']':
		tok = l.newToken(token.RBRACKET)
	case '\'':
		fallthrough
	case '"':
		tok.Type = token.STRING
		tok.Literal, tok.LexError = l.readString()
		if tok.LexError != "" {
			tok.Type = token.ILLEGAL
			tok.Incomplete = l.position == len(l.input)
		}
	case ':':
		tok = l.newToken(token.COLON)
	case 0:
		if l.position == len(l.input) {
			tok.Type = token.EOF
			return tok
		}
		tok = l.newToken(token.ILLEGAL)
		tok.LexError = "unexpected NUL character"
	default:
		if l.isLetter() {
			tok.Literal = l.readIdentifier()
			tok.Type = token.LookupIdent(tok.Literal)

			return tok
		}

		if l.isDigit() {
			tok.Literal = l.readNumber()
			if strings.ContainsAny(tok.Literal, ".eE") {
				tok.Type = token.FLOAT
			} else {
				tok.Type = token.INT
			}

			return tok
		}

		_, size := utf8.DecodeRuneInString(l.input[l.position:])
		tok.Type = token.ILLEGAL
		tok.Literal = l.input[l.position : l.position+size]
		tok.LexError = fmt.Sprintf("unexpected character %q", tok.Literal)
		for i := 0; i < size; i++ {
			l.readChar()
		}
		return tok
	}

	l.readChar()

	return tok
}

func (l *Lexer) skipWhitespace() {
	for l.ch == ' ' || l.ch == '\t' || l.ch == '\n' || l.ch == '\r' {
		l.readChar()
	}
}

func (l *Lexer) readLine() string {
	position := l.position + 1

	for {
		l.readChar()

		if l.ch == '\r' || l.ch == '\n' || l.position == len(l.input) {
			break
		}
	}

	return l.input[position:l.position]
}

func (l *Lexer) readString() (string, string) {
	ch := l.ch
	var b bytes.Buffer
	var message string

	for {
		l.readChar()

		if l.position == len(l.input) {
			return b.String(), "unterminated string literal"
		}

		if l.ch == '\\' {
			if l.readPosition == len(l.input) {
				l.readChar()
				return b.String(), "unterminated string literal"
			}
			switch l.peekChar() {
			case '"':
				b.WriteByte('"')
			case '\'':
				b.WriteByte('\'')
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			case '\\':
				b.WriteByte('\\')
			default:
				if message == "" {
					escaped, _ := utf8.DecodeRuneInString(l.input[l.readPosition:])
					message = fmt.Sprintf("unsupported escape sequence \\%c in string literal", escaped)
				}
			}
			l.readChar()

			continue
		}

		if l.ch == ch {
			break
		}

		b.WriteByte(l.ch)
	}

	return b.String(), message
}

func (l *Lexer) readNumber() string {
	position := l.position
	end := position

	for end < len(l.input) && l.isDigitAt(l.input[end]) {
		end++
	}

	if end+1 < len(l.input) && l.input[end] == '.' && l.isDigitAt(l.input[end+1]) {
		end += 2
		for end < len(l.input) && l.isDigitAt(l.input[end]) {
			end++
		}
	}

	if end < len(l.input) && (l.input[end] == 'e' || l.input[end] == 'E') {
		exponentEnd := end + 1
		if exponentEnd < len(l.input) && (l.input[exponentEnd] == '+' || l.input[exponentEnd] == '-') {
			exponentEnd++
		}
		end = exponentEnd
		for end < len(l.input) && l.isDigitAt(l.input[end]) {
			end++
		}
	}

	for l.position < end {
		l.readChar()
	}

	return l.input[position:end]
}

func (l *Lexer) isDigitAt(ch byte) bool {
	return '0' <= ch && ch <= '9'
}

func (l *Lexer) readIdentifier() string {
	position := l.position

	for l.isLetter() || l.isDigit() {
		l.readChar()
	}

	return l.input[position:l.position]
}

func (l *Lexer) readChar() {
	if l.readPosition > len(l.input) {
		return
	}
	if l.readPosition > 0 {
		switch l.ch {
		case '\r':
			l.location.Line++
			l.location.Column = 1
		case '\n':
			if l.position == 0 || l.input[l.position-1] != '\r' {
				l.location.Line++
			}
			l.location.Column = 1
		default:
			if utf8.RuneStart(l.ch) {
				l.location.Column++
			}
		}
	}
	l.position = l.readPosition
	l.readPosition++
	l.ch = 0
	if l.position < len(l.input) {
		l.ch = l.input[l.position]
	}
}

func (l *Lexer) peekChar() byte {
	if l.readPosition >= len(l.input) {
		return 0
	}

	return l.input[l.readPosition]
}

func (l *Lexer) isDigit() bool {
	return '0' <= l.ch && l.ch <= '9'
}

func (l *Lexer) isLetter() bool {
	return 'a' <= l.ch && l.ch <= 'z' || 'A' <= l.ch && l.ch <= 'Z' || l.ch == '_'
}
