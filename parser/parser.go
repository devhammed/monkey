// Package parser builds Monkey syntax trees from lexer tokens and collects source diagnostics.
package parser

import (
	"fmt"
	"math"
	"monkey/ast"
	"monkey/lexer"
	"monkey/object"
	"monkey/token"
	"strconv"
)

// Precedence represents the binding power of an operator.
type Precedence int

const (
	// Reserve zero so LOWEST is the first usable precedence.
	_ Precedence = iota
	// LOWEST is the starting precedence for a full expression.
	LOWEST
	// ASSIGN is the precedence of assignment.
	ASSIGN
	// EQUALS is the precedence of equality and inequality.
	EQUALS
	// LESSGREATER is the precedence of ordering comparisons.
	LESSGREATER
	// SUM is the precedence of addition and subtraction.
	SUM
	// PRODUCT is the precedence of multiplication and division.
	PRODUCT
	// PREFIX is the precedence of unary operators.
	PREFIX
	// CALL is the precedence of function calls.
	CALL
	// INDEX is the precedence of indexing and field selection.
	INDEX
)

// precedences maps infix and postfix tokens to their binding powers.
var precedences = map[token.Type]Precedence{
	token.ASSIGN:   ASSIGN,
	token.EQ:       EQUALS,
	token.NOTEQ:    EQUALS,
	token.LT:       LESSGREATER,
	token.GT:       LESSGREATER,
	token.PLUS:     SUM,
	token.MINUS:    SUM,
	token.SLASH:    PRODUCT,
	token.ASTERISK: PRODUCT,
	token.LPAREN:   CALL,
	token.LBRACKET: INDEX,
	token.DOT:      INDEX,
}

type (
	// prefixParseFn starts an expression at the current token.
	prefixParseFn func() ast.Expression
	// infixParseFn extends a parsed left operand using the current token.
	infixParseFn func(ast.Expression) ast.Expression
)

// Parser builds a Monkey AST and collects source diagnostics.
type Parser struct {
	// diagnostics holds lexical and syntax errors in the order they were reported.
	diagnostics []object.Diagnostic
	// reported tracks positions that already have a diagnostic.
	reported map[token.Position]bool
	// curToken is the token the active parse routine is handling.
	curToken token.Token
	// peekToken is the next token, available without advancing the parser.
	peekToken token.Token
	// inFinally marks a finally scope where return is not allowed; nested functions start a new scope.
	inFinally bool
	// l supplies tokens as the parser advances.
	l *lexer.Lexer
	// infixParseFns maps tokens that extend an existing expression to their handlers.
	infixParseFns map[token.Type]infixParseFn
	// prefixParseFns maps tokens that can start an expression to their handlers.
	prefixParseFns map[token.Type]prefixParseFn
}

// New creates a parser for the given lexer.
// It registers expression handlers and primes the current token and lookahead.
func New(l *lexer.Lexer) *Parser {
	p := &Parser{
		l:              l,
		reported:       make(map[token.Position]bool),
		infixParseFns:  make(map[token.Type]infixParseFn),
		prefixParseFns: make(map[token.Type]prefixParseFn),
	}

	// PREFIX Operators
	p.registerPrefix(token.IDENT, p.parseIdentifier)
	p.registerPrefix(token.INT, p.parseIntegerLiteral)
	p.registerPrefix(token.FLOAT, p.parseFloatLiteral)
	p.registerPrefix(token.BANG, p.parsePrefixExpression)
	p.registerPrefix(token.MINUS, p.parsePrefixExpression)
	p.registerPrefix(token.TRUE, p.parseBoolean)
	p.registerPrefix(token.FALSE, p.parseBoolean)
	p.registerPrefix(token.NULL, p.parseNull)
	p.registerPrefix(token.LPAREN, p.parseGroupedExpression)
	p.registerPrefix(token.IF, p.parseIfExpression)
	p.registerPrefix(token.FUNCTION, p.parseFunctionLiteral)
	p.registerPrefix(token.STRING, p.parseStringLiteral)
	p.registerPrefix(token.LBRACKET, p.parseArrayLiteral)
	p.registerPrefix(token.LBRACE, p.parseHashLiteral)

	// INFIX Operators
	p.registerInfix(token.PLUS, p.parseInfixExpression)
	p.registerInfix(token.MINUS, p.parseInfixExpression)
	p.registerInfix(token.SLASH, p.parseInfixExpression)
	p.registerInfix(token.ASTERISK, p.parseInfixExpression)
	p.registerInfix(token.EQ, p.parseInfixExpression)
	p.registerInfix(token.NOTEQ, p.parseInfixExpression)
	p.registerInfix(token.LT, p.parseInfixExpression)
	p.registerInfix(token.GT, p.parseInfixExpression)
	p.registerInfix(token.LPAREN, p.parseCallExpression)
	p.registerInfix(token.LBRACKET, p.parseIndexExpression)
	p.registerInfix(token.DOT, p.parseSelectorExpression)
	p.registerInfix(token.ASSIGN, p.parseAssignmentExpression)

	// Read two tokens, so curToken and peekToken are both set
	p.nextToken()
	p.nextToken()

	return p
}

// Errors returns parsing errors as formatted strings.
func (p *Parser) Errors() []string {
	messages := make([]string, 0, len(p.diagnostics))
	for _, d := range p.diagnostics {
		messages = append(messages, d.String())
	}
	return messages
}

// Diagnostics returns structured lexical and syntax errors.
// The returned slice is not a copy.
func (p *Parser) Diagnostics() []object.Diagnostic {
	return p.diagnostics
}

// ParseProgram parses tokens through EOF into a program AST.
// It can return a partial AST alongside errors available through Diagnostics.
func (p *Parser) ParseProgram() *ast.Program {
	program := &ast.Program{}
	program.Statements = []ast.Statement{}

	for p.curToken.Type != token.EOF {
		stmt := p.parseLine(token.EOF)

		if stmt != nil {
			program.Statements = append(program.Statements, stmt)
		}

		p.nextToken()
	}

	return program
}

// peekPrecedence returns the lookahead token's binding power, or LOWEST if it has none.
func (p *Parser) peekPrecedence() Precedence {
	if p, ok := precedences[p.peekToken.Type]; ok {
		return p
	}

	return LOWEST
}

// curPrecedence returns the current token's binding power, or LOWEST if it has none.
func (p *Parser) curPrecedence() Precedence {
	if p, ok := precedences[p.curToken.Type]; ok {
		return p
	}

	return LOWEST
}

// report records only the first diagnostic at a position. An illegal token's
// lexical error takes precedence over the supplied syntax message. EOF and
// tokens marked incomplete produce incomplete diagnostics.
func (p *Parser) report(at token.Token, message string) {
	if p.reported[at.Position] {
		return
	}
	kind := object.SyntaxError
	if at.Type == token.ILLEGAL {
		kind, message = object.LexicalError, at.LexError
	}
	p.reported[at.Position] = true
	p.diagnostics = append(p.diagnostics, object.Diagnostic{
		Kind: kind, Position: at.Position, Message: message,
		Incomplete: at.Type == token.EOF || at.Incomplete,
	})
}

// describeToken names EOF and newlines for diagnostics and quotes other token literals.
func describeToken(t token.Token) string {
	switch t.Type {
	case token.EOF:
		return "end of input"
	case token.NEWLINE:
		return "a newline"
	}
	return fmt.Sprintf("%q", t.Literal)
}

// registerPrefix sets the handler for a token encountered at the start of an expression.
func (p *Parser) registerPrefix(tokenType token.Type, fn prefixParseFn) {
	p.prefixParseFns[tokenType] = fn
}

// registerInfix sets the handler for a token encountered after a left operand.
func (p *Parser) registerInfix(tokenType token.Type, fn infixParseFn) {
	p.infixParseFns[tokenType] = fn
}

// parseLine parses a statement or comment, skipping blank lines. It normally
// leaves the separator or block terminator in lookahead. When the separator is
// missing, it reports an error and skips to a newline, terminator, or EOF.
func (p *Parser) parseLine(end token.Type) ast.Statement {
	switch p.curToken.Type {
	case token.NEWLINE:
		return nil
	case token.HASH:
		return p.parseComment()
	}
	stmt := p.parseStatement()
	if stmt == nil || p.curTokenIs(token.NEWLINE) {
		return stmt
	}
	if !p.peekTokenIs(token.NEWLINE) && !p.peekTokenIs(token.HASH) &&
		!p.peekTokenIs(end) && !p.peekTokenIs(token.EOF) {
		p.report(p.peekToken, fmt.Sprintf("expected a newline between statements, got %s", describeToken(p.peekToken)))
		for !p.peekTokenIs(token.NEWLINE) && !p.peekTokenIs(end) && !p.peekTokenIs(token.EOF) {
			p.nextToken()
		}
	}
	return stmt
}

// parseStatement dispatches on the current token and treats other input as an
// expression statement. It reports catch and finally clauses without a try.
func (p *Parser) parseStatement() ast.Statement {
	switch p.curToken.Type {
	case token.RETURN:
		return p.parseReturnStatement()
	case token.TRY:
		return p.parseTryStatement()
	case token.DEL:
		return p.parseDeleteStatement()
	case token.THROW:
		stmt := &ast.ThrowStatement{Token: p.curToken}
		p.nextToken()
		stmt.Value = p.parseExpression(LOWEST)
		return stmt
	case token.CATCH, token.FINALLY:
		p.report(p.curToken, fmt.Sprintf("%s must follow a try block", p.curToken.Literal))
		return nil
	default:
		return p.parseExpressionStatement()
	}
}

// parseDeleteStatement parses comma-separated delete targets, keeping only
// identifiers and index expressions (including field selectors).
func (p *Parser) parseDeleteStatement() ast.Statement {
	stmt := &ast.DeleteStatement{Token: p.curToken}
	for {
		switch p.peekToken.Type {
		case token.EOF, token.RBRACE, token.HASH:
			p.report(p.peekToken, "del: expected a variable or an indexed item")
			return stmt
		}
		p.nextToken()
		target := p.parseExpression(LOWEST)
		switch target.(type) {
		case *ast.Identifier, *ast.IndexExpression:
			stmt.Targets = append(stmt.Targets, target)
		case nil:
			return stmt
		default:
			p.report(token.Token{Position: target.Position()}, "del: expected a variable or an indexed item")
		}
		if !p.peekTokenIs(token.COMMA) {
			return stmt
		}
		p.nextToken()
	}
}

// parseTryStatement requires a catch or finally clause immediately after the
// try block. Catch can bind an identifier in parentheses and precedes finally
// when both clauses are present.
func (p *Parser) parseTryStatement() ast.Statement {
	stmt := &ast.TryStatement{Token: p.curToken}
	if !p.expectPeek(token.LBRACE) {
		return nil
	}
	stmt.Body = p.parseBlockStatement()
	if p.curTokenIs(token.EOF) {
		return nil
	}

	if p.peekTokenIs(token.CATCH) {
		p.nextToken()
		if p.peekTokenIs(token.LPAREN) {
			p.nextToken()
			if !p.expectPeek(token.IDENT) {
				return nil
			}
			stmt.CatchName = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
			if !p.expectPeek(token.RPAREN) {
				return nil
			}
		}
		if !p.expectPeek(token.LBRACE) {
			return nil
		}
		stmt.Catch = p.parseBlockStatement()
	}
	if p.peekTokenIs(token.FINALLY) {
		p.nextToken()
		if !p.expectPeek(token.LBRACE) {
			return nil
		}
		wasInFinally := p.inFinally
		p.inFinally = true
		stmt.Finally = p.parseBlockStatement()
		p.inFinally = wasInFinally
	}
	if stmt.Catch == nil && stmt.Finally == nil {
		p.report(p.peekToken, fmt.Sprintf("expected 'catch' or 'finally' after try block, got %s", describeToken(p.peekToken)))
		return nil
	}
	return stmt
}

// parseComment preserves the current comment token and its text in the AST.
func (p *Parser) parseComment() ast.Statement {
	return &ast.Comment{Token: p.curToken, Value: p.curToken.Literal}
}

// parseExpressionStatement wraps an expression parsed at LOWEST precedence as a statement.
func (p *Parser) parseExpressionStatement() *ast.ExpressionStatement {
	stmt := &ast.ExpressionStatement{Token: p.curToken}
	stmt.Expression = p.parseExpression(LOWEST)

	return stmt
}

// parseExpression starts at the current token and folds in operators whose
// binding power is strictly greater than precedence. It reports an error if
// the current token has no prefix handler.
func (p *Parser) parseExpression(precedence Precedence) ast.Expression {
	prefix := p.prefixParseFns[p.curToken.Type]

	if prefix == nil {
		p.report(p.curToken, fmt.Sprintf("expected an expression, got %s", describeToken(p.curToken)))

		return nil
	}

	leftExp := prefix()

	for leftExp != nil && precedence < p.peekPrecedence() {
		infix := p.infixParseFns[p.peekToken.Type]

		if infix == nil {
			return leftExp
		}

		p.nextToken()

		leftExp = infix(leftExp)
	}

	return leftExp
}

// parseGroupedExpression parses the contents of parentheses at LOWEST
// precedence and returns the inner expression without a separate grouping node.
func (p *Parser) parseGroupedExpression() ast.Expression {
	p.nextToken()

	exp := p.parseExpression(LOWEST)

	if !p.expectPeek(token.RPAREN) {
		return nil
	}

	return exp
}

// parseIfExpression requires a parenthesized condition and a braced body. An
// immediately following else may contain a block or a nested if wrapped in a block.
func (p *Parser) parseIfExpression() ast.Expression {
	expression := &ast.IfExpression{Token: p.curToken}

	if !p.expectPeek(token.LPAREN) {
		return nil
	}

	p.nextToken()

	expression.Condition = p.parseExpression(LOWEST)

	if !p.expectPeek(token.RPAREN) {
		return nil
	}

	if !p.expectPeek(token.LBRACE) {
		return nil
	}

	expression.Consequence = p.parseBlockStatement()

	if p.peekTokenIs(token.ELSE) {
		p.nextToken()

		if p.peekTokenIs(token.IF) {
			p.nextToken()

			expression.Alternative = &ast.BlockStatement{
				Statements: []ast.Statement{
					&ast.ExpressionStatement{
						Token:      p.curToken,
						Expression: p.parseIfExpression(),
					},
				},
			}

			return expression
		}

		if !p.expectPeek(token.LBRACE) {
			return nil
		}

		expression.Alternative = p.parseBlockStatement()
	}

	return expression
}

// parseFunctionLiteral parses parameters and a braced body. An enclosing
// finally scope does not restrict returns within the function or its defaults.
func (p *Parser) parseFunctionLiteral() ast.Expression {
	// Returns in a nested function (including its defaults) do not exit the enclosing block.
	wasInFinally := p.inFinally
	p.inFinally = false
	defer func() { p.inFinally = wasInFinally }()

	lit := &ast.FunctionLiteral{Token: p.curToken}

	if !p.expectPeek(token.LPAREN) {
		return nil
	}

	lit.Parameters = p.parseFunctionParameters()
	if lit.Parameters == nil {
		return nil
	}

	if !p.expectPeek(token.LBRACE) {
		return nil
	}

	lit.Body = p.parseBlockStatement()

	return lit
}

// parseStringLiteral uses the string value supplied by the lexer without further decoding.
func (p *Parser) parseStringLiteral() ast.Expression {
	return &ast.StringLiteral{Token: p.curToken, Value: p.curToken.Literal}
}

// parseArrayLiteral parses a bracketed expression list, allowing spread elements.
func (p *Parser) parseArrayLiteral() ast.Expression {
	array := &ast.ArrayLiteral{Token: p.curToken}
	array.Elements = p.parseExpressionList(token.RBRACKET)

	return array
}

// parseHashLiteral preserves the source order of key-value pairs and spread
// entries. A spread entry has no key, and a trailing comma is allowed.
func (p *Parser) parseHashLiteral() ast.Expression {
	hash := &ast.HashLiteral{Token: p.curToken, Pairs: []ast.HashEntry{}}

	for !p.peekTokenIs(token.RBRACE) {
		p.nextToken()

		var entry ast.HashEntry
		if p.curTokenIs(token.ELLIPSIS) {
			entry.Value = p.parseSpreadExpression()
		} else {
			entry.Key = p.parseExpression(LOWEST)
			if entry.Key == nil || !p.expectPeek(token.COLON) {
				return nil
			}
			p.nextToken()
			entry.Value = p.parseExpression(LOWEST)
		}
		if entry.Value == nil {
			return nil
		}
		hash.Pairs = append(hash.Pairs, entry)

		if !p.peekTokenIs(token.RBRACE) && !p.expectPeek(token.COMMA) {
			return nil
		}
	}

	if !p.expectPeek(token.RBRACE) {
		return nil
	}

	return hash
}

// parseSelectorExpression lowers a dotted identifier to an index expression
// with a string key, so a field selector can also serve as an indexed target.
func (p *Parser) parseSelectorExpression(exp ast.Expression) ast.Expression {
	dot := p.curToken
	if !p.expectPeek(token.IDENT) {
		return nil
	}
	index := &ast.StringLiteral{Token: p.curToken, Value: p.curToken.Literal}
	return &ast.IndexExpression{Token: dot, Left: exp, Index: index}
}

// parseIndexExpression attaches a bracketed expression to the left operand as
// its index and returns nil if the closing bracket is missing.
func (p *Parser) parseIndexExpression(left ast.Expression) ast.Expression {
	exp := &ast.IndexExpression{Token: p.curToken, Left: left}

	p.nextToken()

	exp.Index = p.parseExpression(LOWEST)

	if !p.expectPeek(token.RBRACKET) {
		return nil
	}

	return exp
}

// parseExpressionList reads comma-separated elements after the current opener.
// It accepts empty lists and trailing commas, and consumes end if present.
// A missing end yields nil; a malformed element may leave a nil list entry.
func (p *Parser) parseExpressionList(end token.Type) []ast.Expression {
	list := []ast.Expression{}

	if p.peekTokenIs(end) {
		p.nextToken()
		return list
	}

	p.nextToken()

	list = append(list, p.parseListElement())

	for p.peekTokenIs(token.COMMA) {
		p.nextToken()
		if p.peekTokenIs(end) {
			break
		}
		p.nextToken()
		list = append(list, p.parseListElement())
	}

	if !p.expectPeek(end) {
		return nil
	}

	return list
}

// parseListElement recognizes a leading ellipsis as spread syntax; otherwise
// it parses a full expression.
func (p *Parser) parseListElement() ast.Expression {
	if p.curTokenIs(token.ELLIPSIS) {
		return p.parseSpreadExpression()
	}
	return p.parseExpression(LOWEST)
}

// parseSpreadExpression parses the full operand after an ellipsis and returns
// nil if parsing the operand yields no expression.
func (p *Parser) parseSpreadExpression() ast.Expression {
	spread := &ast.SpreadExpression{Token: p.curToken}
	p.nextToken()
	spread.Value = p.parseExpression(LOWEST)
	if spread.Value == nil {
		return nil
	}
	return spread
}

// parseAssignmentExpression accepts only identifiers and index expressions on
// the left. Parsing the right side at LOWEST makes chained assignments associate
// from right to left.
func (p *Parser) parseAssignmentExpression(exp ast.Expression) ast.Expression {
	switch exp.(type) {
	case *ast.Identifier, *ast.IndexExpression:
	default:
		p.report(p.curToken, "left side of '=' must be a variable or an indexed item")

		return nil
	}

	ae := &ast.AssignmentExpression{Token: p.curToken, Left: exp}

	p.nextToken()

	ae.Value = p.parseExpression(LOWEST)

	return ae
}

// parseFunctionParameters parses a parenthesized list of names with optional
// defaults, a final rest parameter, and an optional trailing comma. It reports
// required parameters after defaults and rejects defaults on rest parameters.
// It can recover at a comma or closing parenthesis to continue parsing the function.
func (p *Parser) parseFunctionParameters() []ast.Parameter {
	parameters := []ast.Parameter{}
	if p.peekTokenIs(token.RPAREN) {
		p.nextToken()
		return parameters
	}

	hasDefault := false
	for {
		rest := p.peekTokenIs(token.ELLIPSIS)
		if rest {
			p.nextToken()
		}
		if p.expectPeek(token.IDENT) {
			name := p.curToken
			param := ast.Parameter{Name: &ast.Identifier{Token: name, Value: name.Literal}, Rest: rest}
			if p.peekTokenIs(token.ASSIGN) {
				p.nextToken()
				if rest {
					p.report(p.curToken, fmt.Sprintf("rest parameter %q cannot have a default", name.Literal))
				} else {
					hasDefault = true
				}
				switch p.peekToken.Type {
				case token.COMMA, token.RPAREN, token.EOF:
					p.report(p.peekToken, fmt.Sprintf("expected a default expression for parameter %q", name.Literal))
				default:
					p.nextToken()
					value := p.parseExpression(LOWEST)
					if !rest {
						param.Default = value
					}
				}
			} else if hasDefault && !rest {
				p.report(name, fmt.Sprintf("required parameter %q cannot follow a parameter with a default", name.Literal))
			}
			parameters = append(parameters, param)
		} else {
			// Keep the closing delimiter in lookahead so we can still parse the body.
			for !p.peekTokenIs(token.RPAREN) && !p.peekTokenIs(token.COMMA) {
				if p.peekTokenIs(token.EOF) || p.peekTokenIs(token.LBRACE) || p.peekTokenIs(token.RBRACE) {
					return nil
				}
				p.nextToken()
			}
		}
		if !p.peekTokenIs(token.COMMA) {
			break
		}
		p.nextToken()
		if p.peekTokenIs(token.RPAREN) {
			break
		}
		if rest && !p.peekTokenIs(token.EOF) {
			p.report(p.peekToken, "rest parameter must be last")
		}
	}

	if !p.expectPeek(token.RPAREN) {
		return nil
	}

	return parameters
}

// parseBlockStatement reads statements after the current opening brace and
// stops with the closing brace or EOF as the current token. At EOF it reports
// the missing brace and returns the partial block.
func (p *Parser) parseBlockStatement() *ast.BlockStatement {
	block := &ast.BlockStatement{Token: p.curToken}
	block.Statements = []ast.Statement{}

	p.nextToken()

	for !p.curTokenIs(token.RBRACE) && !p.curTokenIs(token.EOF) {
		stmt := p.parseLine(token.RBRACE)

		if stmt != nil {
			block.Statements = append(block.Statements, stmt)
		}

		p.nextToken()
	}

	if p.curTokenIs(token.EOF) {
		p.report(p.curToken, fmt.Sprintf("expected '}' to close block opened at %s, got end of input", block.Position()))
	}
	return block
}

// parseCallExpression uses the left operand as the callee and parses its
// parenthesized arguments, allowing spread arguments.
func (p *Parser) parseCallExpression(function ast.Expression) ast.Expression {
	exp := &ast.CallExpression{Token: p.curToken, Function: function}
	exp.Arguments = p.parseExpressionList(token.RPAREN)

	return exp
}

// parseBoolean derives the literal value from the current token type.
func (p *Parser) parseBoolean() ast.Expression {
	return &ast.Boolean{Token: p.curToken, Value: p.curTokenIs(token.TRUE)}
}

// parseNull builds a null literal at the current token's source position.
func (p *Parser) parseNull() ast.Expression {
	return &ast.Null{Token: p.curToken}
}

// parsePrefixExpression parses a unary operand at PREFIX precedence, so calls,
// indexing, and field selection bind more tightly than the unary operator.
func (p *Parser) parsePrefixExpression() ast.Expression {
	expression := &ast.PrefixExpression{
		Token:    p.curToken,
		Operator: p.curToken.Literal,
	}

	p.nextToken()

	expression.Right = p.parseExpression(PREFIX)

	return expression
}

// parseInfixExpression parses the right operand at the current operator's
// precedence so binary operators at the same level associate from left to right.
func (p *Parser) parseInfixExpression(left ast.Expression) ast.Expression {
	expression := &ast.InfixExpression{
		Token:    p.curToken,
		Operator: p.curToken.Literal,
		Left:     left,
	}

	precedence := p.curPrecedence()

	p.nextToken()

	expression.Right = p.parseExpression(precedence)

	return expression
}

// parseIdentifier preserves the current token's spelling as the identifier name.
func (p *Parser) parseIdentifier() ast.Expression {
	return &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
}

// parseIntegerLiteral converts the token to a signed 64-bit integer with
// base inference and reports invalid or out-of-range values.
func (p *Parser) parseIntegerLiteral() ast.Expression {
	lit := &ast.IntegerLiteral{Token: p.curToken}
	value, err := strconv.ParseInt(p.curToken.Literal, 0, 64)

	if err != nil {
		p.report(p.curToken, fmt.Sprintf("invalid or out-of-range integer literal %q", p.curToken.Literal))

		return nil
	}

	lit.Value = value

	return lit
}

// parseFloatLiteral converts the token to a 64-bit floating-point value and
// reports conversion errors or infinity.
func (p *Parser) parseFloatLiteral() ast.Expression {
	lit := &ast.FloatLiteral{Token: p.curToken}
	value, err := strconv.ParseFloat(p.curToken.Literal, 64)
	if err != nil || math.IsInf(value, 0) {
		p.report(p.curToken, fmt.Sprintf("invalid or out-of-range floating-point literal %q", p.curToken.Literal))
		return nil
	}
	lit.Value = value
	return lit
}

// parseReturnStatement parses a required return value even when the enclosing
// finally scope makes the return itself a syntax error.
func (p *Parser) parseReturnStatement() *ast.ReturnStatement {
	if p.inFinally {
		p.report(p.curToken, "return is not allowed inside a finally block")
	}
	stmt := &ast.ReturnStatement{Token: p.curToken}

	p.nextToken()

	stmt.ReturnValue = p.parseExpression(LOWEST)

	return stmt
}

// curTokenIs tests the current token's type without advancing the parser.
func (p *Parser) curTokenIs(t token.Type) bool {
	return p.curToken.Type == t
}

// peekTokenIs tests the lookahead token's type without advancing the parser.
func (p *Parser) peekTokenIs(t token.Type) bool {
	return p.peekToken.Type == t
}

// expectPeek advances past the current token when the lookahead matches t.
// Otherwise it reports an error and leaves both tokens unchanged.
func (p *Parser) expectPeek(t token.Type) bool {
	if p.peekTokenIs(t) {
		p.nextToken()

		return true
	}

	p.peekError(t)

	return false
}

// peekError reports an expected token type against the actual lookahead
// without consuming it.
func (p *Parser) peekError(t token.Type) {
	expected := fmt.Sprintf("%q", t)
	if t == token.IDENT {
		expected = "an identifier"
	}
	p.report(p.peekToken, fmt.Sprintf("expected %s, got %s", expected, describeToken(p.peekToken)))
}

// nextToken promotes lookahead to the current token and reads a replacement.
// It reports a lexical error if the promoted token is illegal.
func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	if p.curToken.Type == token.ILLEGAL {
		p.report(p.curToken, p.curToken.LexError)
	}
	p.peekToken = p.l.NextToken()
}
