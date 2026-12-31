package ast

import (
	"bytes"
	"monkey/token"
	"strings"
)

// Node interface represents a single node
type Node interface {
	TokenLiteral() string
	Position() token.Position
	String() string
}

// Statement interface represents a statement
type Statement interface {
	Node
	statementNode()
}

// Expression interface represents an expression
type Expression interface {
	Node
	expressionNode()
}

// Program struct represents a source code
type Program struct {
	Statements []Statement
}

// TokenLiteral returns the first statement literal token
func (p *Program) TokenLiteral() string {
	if len(p.Statements) > 0 {
		return p.Statements[0].TokenLiteral()
	}

	return ""
}

func (p *Program) Position() token.Position {
	if len(p.Statements) > 0 {
		return p.Statements[0].Position()
	}
	return token.Position{}
}

func (p *Program) String() string {
	var out bytes.Buffer

	for _, s := range p.Statements {
		out.WriteString(s.String())
	}

	return out.String()
}

type Identifier struct {
	Token token.Token // the token.IDENT token
	Value string
}

func (i *Identifier) expressionNode() {}

func (i *Identifier) TokenLiteral() string {
	return i.Token.Literal
}

func (i *Identifier) Position() token.Position { return i.Token.Position }

func (i *Identifier) String() string {
	return i.Value
}

type ReturnStatement struct {
	Token       token.Token
	ReturnValue Expression
}

func (rs *ReturnStatement) statementNode() {}

func (rs *ReturnStatement) TokenLiteral() string {
	return rs.Token.Literal
}

func (rs *ReturnStatement) Position() token.Position { return rs.Token.Position }

func (rs *ReturnStatement) String() string {
	var out bytes.Buffer
	out.WriteString(rs.TokenLiteral() + " ")

	if rs.ReturnValue != nil {
		out.WriteString(rs.ReturnValue.String())
	}

	out.WriteString(";")

	return out.String()
}

type ExpressionStatement struct {
	Token      token.Token // the first token of the expression
	Expression Expression
}

func (es *ExpressionStatement) statementNode() {}

func (es *ExpressionStatement) TokenLiteral() string {
	return es.Token.Literal
}

func (es *ExpressionStatement) Position() token.Position { return es.Token.Position }

func (es *ExpressionStatement) String() string {
	if es.Expression != nil {
		return es.Expression.String()
	}

	return ""
}

type IntegerLiteral struct {
	Token token.Token
	Value int64
}

type FloatLiteral struct {
	Token token.Token
	Value float64
}

func (fl *FloatLiteral) expressionNode() {}

func (fl *FloatLiteral) TokenLiteral() string {
	return fl.Token.Literal
}

func (fl *FloatLiteral) Position() token.Position { return fl.Token.Position }

func (fl *FloatLiteral) String() string {
	return fl.Token.Literal
}

func (il *IntegerLiteral) expressionNode() {}

func (il *IntegerLiteral) TokenLiteral() string {
	return il.Token.Literal
}

func (il *IntegerLiteral) Position() token.Position { return il.Token.Position }

func (il *IntegerLiteral) String() string {
	return il.Token.Literal
}

type PrefixExpression struct {
	Token    token.Token // The prefix token, e.g. !
	Operator string
	Right    Expression
}

func (pe *PrefixExpression) expressionNode() {}

func (pe *PrefixExpression) TokenLiteral() string {
	return pe.Token.Literal
}

func (pe *PrefixExpression) Position() token.Position { return pe.Token.Position }

func (pe *PrefixExpression) String() string {
	var out bytes.Buffer

	out.WriteString("(")
	out.WriteString(pe.Operator)
	out.WriteString(pe.Right.String())
	out.WriteString(")")

	return out.String()
}

type InfixExpression struct {
	Token    token.Token // The operator token, e.g. +
	Left     Expression
	Operator string
	Right    Expression
}

func (oe *InfixExpression) expressionNode() {}

func (oe *InfixExpression) TokenLiteral() string {
	return oe.Token.Literal
}

func (oe *InfixExpression) Position() token.Position { return oe.Token.Position }

func (oe *InfixExpression) String() string {
	var out bytes.Buffer

	out.WriteString("(")
	out.WriteString(oe.Left.String())
	out.WriteString(" " + oe.Operator + " ")
	out.WriteString(oe.Right.String())
	out.WriteString(")")

	return out.String()
}

type Boolean struct {
	Token token.Token
	Value bool
}

func (b *Boolean) expressionNode() {}

func (b *Boolean) TokenLiteral() string {
	return b.Token.Literal
}

func (b *Boolean) Position() token.Position { return b.Token.Position }

func (b *Boolean) String() string {
	return b.Token.Literal
}

type Null struct {
	Token token.Token
}

func (b *Null) expressionNode() {}

func (b *Null) TokenLiteral() string {
	return b.Token.Literal
}

func (b *Null) Position() token.Position { return b.Token.Position }

func (b *Null) String() string {
	return b.Token.Literal
}

type IfExpression struct {
	Token       token.Token // The 'if' token
	Condition   Expression
	Consequence *BlockStatement
	Alternative *BlockStatement
}

func (ie *IfExpression) expressionNode() {}

func (ie *IfExpression) TokenLiteral() string {
	return ie.Token.Literal
}

func (ie *IfExpression) Position() token.Position { return ie.Token.Position }

func (ie *IfExpression) String() string {
	var out bytes.Buffer

	out.WriteString("if")
	out.WriteString(ie.Condition.String())
	out.WriteString(" ")
	out.WriteString(ie.Consequence.String())

	if ie.Alternative != nil {
		out.WriteString(" else ")
		out.WriteString(ie.Alternative.String())
	}

	return out.String()
}

type BlockStatement struct {
	Token      token.Token // the { token
	Statements []Statement
}

func (bs *BlockStatement) statementNode() {}

func (bs *BlockStatement) TokenLiteral() string {
	return bs.Token.Literal
}

func (bs *BlockStatement) Position() token.Position { return bs.Token.Position }

func (bs *BlockStatement) String() string {
	var out bytes.Buffer

	for _, s := range bs.Statements {
		out.WriteString(s.String())
	}

	return out.String()
}

type Parameter struct {
	Name    *Identifier
	Default Expression
}

func (p Parameter) String() string {
	if p.Default == nil {
		return p.Name.String()
	}
	return p.Name.String() + " = " + p.Default.String()
}

type FunctionLiteral struct {
	Token      token.Token // The 'fn' token
	Parameters []Parameter
	Body       *BlockStatement
}

func (fl *FunctionLiteral) expressionNode() {}

func (fl *FunctionLiteral) TokenLiteral() string {
	return fl.Token.Literal
}

func (fl *FunctionLiteral) Position() token.Position { return fl.Token.Position }

func (fl *FunctionLiteral) String() string {
	var out bytes.Buffer
	var params []string

	for _, p := range fl.Parameters {
		params = append(params, p.String())
	}

	out.WriteString(fl.TokenLiteral())
	out.WriteString("(")
	out.WriteString(strings.Join(params, ", "))
	out.WriteString(") ")
	out.WriteString(fl.Body.String())

	return out.String()
}

type CallExpression struct {
	Token     token.Token // The '(' token
	Function  Expression  // Identifier or FunctionLiteral
	Arguments []Expression
}

func (ce *CallExpression) expressionNode() {}

func (ce *CallExpression) TokenLiteral() string {
	return ce.Token.Literal
}

func (ce *CallExpression) Position() token.Position { return ce.Token.Position }

func (ce *CallExpression) String() string {
	var out bytes.Buffer
	var args []string

	for _, a := range ce.Arguments {
		args = append(args, a.String())
	}

	out.WriteString(ce.Function.String())
	out.WriteString("(")
	out.WriteString(strings.Join(args, ", "))
	out.WriteString(")")

	return out.String()
}

type StringLiteral struct {
	Token token.Token
	Value string
}

func (sl *StringLiteral) expressionNode()      {}
func (sl *StringLiteral) TokenLiteral() string { return sl.Token.Literal }

func (sl *StringLiteral) Position() token.Position { return sl.Token.Position }
func (sl *StringLiteral) String() string           { return sl.Token.Literal }

type ArrayLiteral struct {
	Token    token.Token // the '[' token
	Elements []Expression
}

func (al *ArrayLiteral) expressionNode()      {}
func (al *ArrayLiteral) TokenLiteral() string { return al.Token.Literal }

func (al *ArrayLiteral) Position() token.Position { return al.Token.Position }
func (al *ArrayLiteral) String() string {
	var out bytes.Buffer
	var elements []string

	for _, el := range al.Elements {
		elements = append(elements, el.String())
	}

	out.WriteString("[")
	out.WriteString(strings.Join(elements, ", "))
	out.WriteString("]")

	return out.String()
}

type IndexExpression struct {
	Token token.Token // The [ token
	Left  Expression
	Index Expression
}

func (ie *IndexExpression) expressionNode() {}

func (ie *IndexExpression) TokenLiteral() string {
	return ie.Token.Literal
}

func (ie *IndexExpression) Position() token.Position { return ie.Token.Position }

func (ie *IndexExpression) String() string {
	var out bytes.Buffer

	out.WriteString("(")
	out.WriteString(ie.Left.String())
	out.WriteString("[")
	out.WriteString(ie.Index.String())
	out.WriteString("])")

	return out.String()
}

type HashLiteral struct {
	Token token.Token // the '{' token
	Pairs map[Expression]Expression
}

func (hl *HashLiteral) expressionNode() {}

func (hl *HashLiteral) TokenLiteral() string {
	return hl.Token.Literal
}

func (hl *HashLiteral) Position() token.Position { return hl.Token.Position }

func (hl *HashLiteral) String() string {
	var out bytes.Buffer
	var pairs []string

	for key, value := range hl.Pairs {
		pairs = append(pairs, key.String()+":"+value.String())
	}

	out.WriteString("{")
	out.WriteString(strings.Join(pairs, ", "))
	out.WriteString("}")

	return out.String()
}

// AssignmentExpression represents an assignment expression of the form:
// x = 1 or xs[1] = 2
type AssignmentExpression struct {
	Token token.Token // The = token
	Left  Expression
	Value Expression
}

func (ae *AssignmentExpression) expressionNode() {}

// TokenLiteral prints the literal value of the token associated with this node
func (ae *AssignmentExpression) TokenLiteral() string {
	return ae.Token.Literal
}

func (ae *AssignmentExpression) Position() token.Position { return ae.Token.Position }

// String returns a stringified version of the AST for debugging
func (ae *AssignmentExpression) String() string {
	var out bytes.Buffer

	out.WriteString(ae.Left.String() + " ")
	out.WriteString(ae.TokenLiteral())
	out.WriteString(" " + ae.Value.String() + ";")

	return out.String()
}

type TryStatement struct {
	Token     token.Token
	Body      *BlockStatement
	CatchName *Identifier
	Catch     *BlockStatement
	Finally   *BlockStatement
}

func (s *TryStatement) statementNode()           {}
func (s *TryStatement) TokenLiteral() string     { return s.Token.Literal }
func (s *TryStatement) Position() token.Position { return s.Token.Position }
func (s *TryStatement) String() string {
	var out strings.Builder
	out.WriteString("try { " + s.Body.String() + " }")
	if s.Catch != nil {
		out.WriteString(" catch")
		if s.CatchName != nil {
			out.WriteString(" (" + s.CatchName.String() + ")")
		}
		out.WriteString(" { " + s.Catch.String() + " }")
	}
	if s.Finally != nil {
		out.WriteString(" finally { " + s.Finally.String() + " }")
	}
	return out.String()
}

type ThrowStatement struct {
	Token token.Token
	Value Expression
}

func (s *ThrowStatement) statementNode()           {}
func (s *ThrowStatement) TokenLiteral() string     { return s.Token.Literal }
func (s *ThrowStatement) Position() token.Position { return s.Token.Position }
func (s *ThrowStatement) String() string {
	if s.Value == nil {
		return s.TokenLiteral()
	}
	return s.TokenLiteral() + " " + s.Value.String() + ";"
}

// Comment is a comment
type Comment struct {
	Token token.Token // the token.COMMENT token
	Value string
}

func (c *Comment) statementNode() {}

// TokenLiteral prints the literal value of the token associated with this node
func (c *Comment) TokenLiteral() string { return c.Token.Literal }

func (c *Comment) Position() token.Position { return c.Token.Position }

// String returns a stringified version of the AST for debugging
func (c *Comment) String() string {
	var out bytes.Buffer

	out.WriteString(c.TokenLiteral() + " ")
	out.WriteString(c.Value)

	return out.String()
}
