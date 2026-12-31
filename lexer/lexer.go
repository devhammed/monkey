// Package lexer turns Monkey source code into a stream of tokens.
package lexer

import (
	"bytes"
	"fmt"
	"monkey/token"
	"strings"
	"unicode/utf8"
)

// Lexer scans Monkey source code and tracks token positions.
// Create a Lexer with [New] or [NewSource].
type Lexer struct {
	// input is the source text, indexed by byte while scanning.
	input string
	// position is the current byte offset, equal to len(input) at EOF.
	position int
	// readPosition is the offset read by the next advance; it is past len(input) at EOF.
	readPosition int
	// ch is the current byte, or zero at EOF. An embedded NUL is distinguished by position.
	ch byte
	// location is the source name and one-based line and column at the current position.
	location token.Position
	// canEndLine records whether the next line break can terminate a statement.
	// A comment leaves this state unchanged.
	canEndLine bool
}

// New returns a lexer for input with no source name.
func New(input string) *Lexer {
	return NewSource(input, "")
}

// NewSource returns a lexer for input that uses file as the source name in
// each token's position.
func NewSource(input, file string) *Lexer {
	l := &Lexer{input: input, location: token.Position{File: file, Line: 1, Column: 1}}
	l.readChar()

	return l
}

// newToken builds a token from the current byte without advancing or setting its position.
func (l *Lexer) newToken(tokenType token.Type) token.Token {
	return token.Token{Type: tokenType, Literal: string(l.ch)}
}

// NextToken returns the next token with its starting position. A line break
// after a token that can end a statement is returned as [token.NEWLINE].
// A CRLF pair counts as one line break, and a comment does not affect whether
// that break is emitted.
func (l *Lexer) NextToken() (tok token.Token) {
	for {
		switch l.ch {
		case ' ', '\t':
			l.readChar()
		case '\r', '\n':
			start, ch := l.location, l.ch
			l.readChar()
			if ch == '\r' && l.ch == '\n' {
				l.readChar()
			}
			if l.canEndLine {
				l.canEndLine = false
				return token.Token{Type: token.NEWLINE, Literal: "\n", Position: start}
			}
		default:
			return l.readToken()
		}
	}
}

// readToken scans one token from the current position after NextToken handles
// whitespace. It records the token's starting position and updates newline
// eligibility. Lexical errors are returned as [token.ILLEGAL] tokens.
func (l *Lexer) readToken() (tok token.Token) {
	start := l.location
	defer func() {
		tok.Position = start
		switch tok.Type {
		case token.IDENT, token.INT, token.FLOAT, token.STRING, token.TRUE, token.FALSE, token.NULL,
			token.RETURN, token.THROW, token.RPAREN, token.RBRACKET, token.RBRACE, token.ILLEGAL:
			l.canEndLine = true
		case token.HASH:
			// A comment does not change whether the preceding token ends a statement.
		default:
			l.canEndLine = false
		}
	}()

	switch l.ch {
	case '#':
		tok.Type = token.HASH
		tok.Literal = l.readLine()
		return tok
	case '.':
		if strings.HasPrefix(l.input[l.position:], "...") {
			l.readChar()
			l.readChar()
			tok = token.Token{Type: token.ELLIPSIS, Literal: "..."}
		} else {
			tok = l.newToken(token.DOT)
		}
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
		tok = l.newToken(token.ILLEGAL)
		tok.LexError = "semicolons are not allowed; use a newline between statements"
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

// readLine returns the text after the current comment marker, leaving the
// cursor on the line break or at EOF.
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

// readString decodes escapes after the opening quote and returns the decoded
// text and an error message, empty on success. It stops on the matching quote
// or at EOF; an unterminated string takes precedence over an unsupported escape.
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

// readNumber scans a digit-led literal and leaves the cursor after it. A dot
// is consumed only if followed by a digit. An exponent marker and its optional
// sign are kept even without exponent digits so the parser can report the error.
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

// isDigitAt reports whether ch is an ASCII decimal digit without moving the cursor.
func (l *Lexer) isDigitAt(ch byte) bool {
	return '0' <= ch && ch <= '9'
}

// readIdentifier scans an ASCII identifier, including any digits after the
// first character, and leaves the cursor on the first byte outside the name or at EOF.
func (l *Lexer) readIdentifier() string {
	position := l.position

	for l.isLetter() || l.isDigit() {
		l.readChar()
	}

	return l.input[position:l.position]
}

// readChar advances by one byte, counting UTF-8 rune starts as columns and
// CRLF as one line break. Calls after reaching EOF leave the cursor unchanged.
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

// peekChar returns the next byte without advancing, or zero if none remains.
func (l *Lexer) peekChar() byte {
	if l.readPosition >= len(l.input) {
		return 0
	}

	return l.input[l.readPosition]
}

// isDigit reports whether the current byte is an ASCII decimal digit.
func (l *Lexer) isDigit() bool {
	return '0' <= l.ch && l.ch <= '9'
}

// isLetter reports whether the current byte can start an identifier: an ASCII
// letter or underscore.
func (l *Lexer) isLetter() bool {
	return 'a' <= l.ch && l.ch <= 'z' || 'A' <= l.ch && l.ch <= 'Z' || l.ch == '_'
}
