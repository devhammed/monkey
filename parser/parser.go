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

// Precedence represents the binding power of an operator
type Precedence int

const (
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
	prefixParseFn func() ast.Expression
	infixParseFn  func(ast.Expression) ast.Expression
)

// Parser builds a Monkey AST and collects source diagnostics.
type Parser struct {
	diagnostics    []object.Diagnostic
	reported       map[token.Position]bool
	curToken       token.Token
	peekToken      token.Token
	inFinally      bool
	l              *lexer.Lexer
	infixParseFns  map[token.Type]infixParseFn
	prefixParseFns map[token.Type]prefixParseFn
}

// New creates a parser for the given lexer.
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

// Errors returns list of parsing errors
func (p *Parser) Errors() []string {
	messages := make([]string, 0, len(p.diagnostics))
	for _, d := range p.diagnostics {
		messages = append(messages, d.String())
	}
	return messages
}

// Diagnostics returns structured lexical and syntax errors.
func (p *Parser) Diagnostics() []object.Diagnostic {
	return p.diagnostics
}

// ParseProgram parses the AST starting from the root node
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

func (p *Parser) peekPrecedence() Precedence {
	if p, ok := precedences[p.peekToken.Type]; ok {
		return p
	}

	return LOWEST
}

func (p *Parser) curPrecedence() Precedence {
	if p, ok := precedences[p.curToken.Type]; ok {
		return p
	}

	return LOWEST
}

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

func describeToken(t token.Token) string {
	switch t.Type {
	case token.EOF:
		return "end of input"
	case token.NEWLINE:
		return "a newline"
	}
	return fmt.Sprintf("%q", t.Literal)
}

func (p *Parser) registerPrefix(tokenType token.Type, fn prefixParseFn) {
	p.prefixParseFns[tokenType] = fn
}

func (p *Parser) registerInfix(tokenType token.Type, fn infixParseFn) {
	p.infixParseFns[tokenType] = fn
}

// parseLine leaves the separator or block terminator in lookahead.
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

func (p *Parser) parseComment() ast.Statement {
	return &ast.Comment{Token: p.curToken, Value: p.curToken.Literal}
}

func (p *Parser) parseExpressionStatement() *ast.ExpressionStatement {
	stmt := &ast.ExpressionStatement{Token: p.curToken}
	stmt.Expression = p.parseExpression(LOWEST)

	return stmt
}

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

func (p *Parser) parseGroupedExpression() ast.Expression {
	p.nextToken()

	exp := p.parseExpression(LOWEST)

	if !p.expectPeek(token.RPAREN) {
		return nil
	}

	return exp
}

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

func (p *Parser) parseStringLiteral() ast.Expression {
	return &ast.StringLiteral{Token: p.curToken, Value: p.curToken.Literal}
}

func (p *Parser) parseArrayLiteral() ast.Expression {
	array := &ast.ArrayLiteral{Token: p.curToken}
	array.Elements = p.parseExpressionList(token.RBRACKET)

	return array
}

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

func (p *Parser) parseSelectorExpression(exp ast.Expression) ast.Expression {
	dot := p.curToken
	if !p.expectPeek(token.IDENT) {
		return nil
	}
	index := &ast.StringLiteral{Token: p.curToken, Value: p.curToken.Literal}
	return &ast.IndexExpression{Token: dot, Left: exp, Index: index}
}

func (p *Parser) parseIndexExpression(left ast.Expression) ast.Expression {
	exp := &ast.IndexExpression{Token: p.curToken, Left: left}

	p.nextToken()

	exp.Index = p.parseExpression(LOWEST)

	if !p.expectPeek(token.RBRACKET) {
		return nil
	}

	return exp
}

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

func (p *Parser) parseListElement() ast.Expression {
	if p.curTokenIs(token.ELLIPSIS) {
		return p.parseSpreadExpression()
	}
	return p.parseExpression(LOWEST)
}

func (p *Parser) parseSpreadExpression() ast.Expression {
	spread := &ast.SpreadExpression{Token: p.curToken}
	p.nextToken()
	spread.Value = p.parseExpression(LOWEST)
	if spread.Value == nil {
		return nil
	}
	return spread
}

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

func (p *Parser) parseCallExpression(function ast.Expression) ast.Expression {
	exp := &ast.CallExpression{Token: p.curToken, Function: function}
	exp.Arguments = p.parseExpressionList(token.RPAREN)

	return exp
}

func (p *Parser) parseBoolean() ast.Expression {
	return &ast.Boolean{Token: p.curToken, Value: p.curTokenIs(token.TRUE)}
}

func (p *Parser) parseNull() ast.Expression {
	return &ast.Null{Token: p.curToken}
}

func (p *Parser) parsePrefixExpression() ast.Expression {
	expression := &ast.PrefixExpression{
		Token:    p.curToken,
		Operator: p.curToken.Literal,
	}

	p.nextToken()

	expression.Right = p.parseExpression(PREFIX)

	return expression
}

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

func (p *Parser) parseIdentifier() ast.Expression {
	return &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
}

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

func (p *Parser) parseReturnStatement() *ast.ReturnStatement {
	if p.inFinally {
		p.report(p.curToken, "return is not allowed inside a finally block")
	}
	stmt := &ast.ReturnStatement{Token: p.curToken}

	p.nextToken()

	stmt.ReturnValue = p.parseExpression(LOWEST)

	return stmt
}

func (p *Parser) curTokenIs(t token.Type) bool {
	return p.curToken.Type == t
}

func (p *Parser) peekTokenIs(t token.Type) bool {
	return p.peekToken.Type == t
}

func (p *Parser) expectPeek(t token.Type) bool {
	if p.peekTokenIs(t) {
		p.nextToken()

		return true
	}

	p.peekError(t)

	return false
}

func (p *Parser) peekError(t token.Type) {
	expected := fmt.Sprintf("%q", t)
	if t == token.IDENT {
		expected = "an identifier"
	}
	p.report(p.peekToken, fmt.Sprintf("expected %s, got %s", expected, describeToken(p.peekToken)))
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	if p.curToken.Type == token.ILLEGAL {
		p.report(p.curToken, p.curToken.LexError)
	}
	p.peekToken = p.l.NextToken()
}
