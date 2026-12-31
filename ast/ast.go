// Package ast defines the nodes of a Monkey abstract syntax tree.
package ast

import (
	"bytes"
	"monkey/token"
	"strings"
)

// Node is the common interface for abstract syntax tree nodes.
type Node interface {
	// TokenLiteral returns the literal of the token associated with the node.
	TokenLiteral() string
	// Position returns the source position associated with the node.
	Position() token.Position
	// String returns a representation for debugging, not necessarily valid source.
	String() string
}

// Statement is a node that can appear in a program or block's statement list.
type Statement interface {
	Node
	// statementNode marks a node as a statement rather than an expression.
	statementNode()
}

// Expression is a node that represents an expression.
type Expression interface {
	Node
	// expressionNode marks a node as an expression rather than a statement.
	expressionNode()
}

// Program is the root of a parsed source unit.
type Program struct {
	// Statements holds the top-level statements in source order.
	Statements []Statement
}

// TokenLiteral returns the first statement's token literal, or an empty string if there are no statements.
func (p *Program) TokenLiteral() string {
	if len(p.Statements) > 0 {
		return p.Statements[0].TokenLiteral()
	}

	return ""
}

// Position returns the first statement's position, or the zero position if there are no statements.
func (p *Program) Position() token.Position {
	if len(p.Statements) > 0 {
		return p.Statements[0].Position()
	}
	return token.Position{}
}

// String joins the statements' debug representations with newlines.
func (p *Program) String() string {
	var out bytes.Buffer

	for i, s := range p.Statements {
		if i > 0 {
			out.WriteByte('\n')
		}
		out.WriteString(s.String())
	}

	return out.String()
}

// Identifier represents a name in the source.
type Identifier struct {
	// Token is the identifier token.
	Token token.Token
	// Value is the identifier's name.
	Value string
}

// expressionNode makes Identifier satisfy Expression.
func (i *Identifier) expressionNode() {}

// TokenLiteral returns the identifier token's literal.
func (i *Identifier) TokenLiteral() string {
	return i.Token.Literal
}

// Position returns the identifier token's position.
func (i *Identifier) Position() token.Position { return i.Token.Position }

// String returns the identifier's name.
func (i *Identifier) String() string {
	return i.Value
}

// ReturnStatement represents a return from a function.
type ReturnStatement struct {
	// Token is the return keyword token.
	Token token.Token
	// ReturnValue is the expression whose value is returned.
	ReturnValue Expression
}

// statementNode makes ReturnStatement satisfy Statement.
func (rs *ReturnStatement) statementNode() {}

// TokenLiteral returns the return keyword token's literal.
func (rs *ReturnStatement) TokenLiteral() string {
	return rs.Token.Literal
}

// Position returns the return keyword's position.
func (rs *ReturnStatement) Position() token.Position { return rs.Token.Position }

// String formats the return keyword followed by a space and the value, if present.
func (rs *ReturnStatement) String() string {
	var out bytes.Buffer
	out.WriteString(rs.TokenLiteral())
	out.WriteByte(' ')

	if rs.ReturnValue != nil {
		out.WriteString(rs.ReturnValue.String())
	}

	return out.String()
}

// ExpressionStatement wraps an expression used as a statement.
type ExpressionStatement struct {
	// Token is the first token of the expression.
	Token token.Token
	// Expression is the expression used as a statement.
	Expression Expression
}

// statementNode makes ExpressionStatement satisfy Statement.
func (es *ExpressionStatement) statementNode() {}

// TokenLiteral returns the first token's literal.
func (es *ExpressionStatement) TokenLiteral() string {
	return es.Token.Literal
}

// Position returns the first token's position.
func (es *ExpressionStatement) Position() token.Position { return es.Token.Position }

// String returns the expression's debug representation, or an empty string if it is nil.
func (es *ExpressionStatement) String() string {
	if es.Expression != nil {
		return es.Expression.String()
	}

	return ""
}

// IntegerLiteral represents an integer literal.
type IntegerLiteral struct {
	// Token is the integer literal token.
	Token token.Token
	// Value is the parsed integer.
	Value int64
}

// FloatLiteral represents a floating-point literal.
type FloatLiteral struct {
	// Token is the floating-point literal token.
	Token token.Token
	// Value is the parsed floating-point number.
	Value float64
}

// expressionNode makes FloatLiteral satisfy Expression.
func (fl *FloatLiteral) expressionNode() {}

// TokenLiteral returns the floating-point token's literal.
func (fl *FloatLiteral) TokenLiteral() string {
	return fl.Token.Literal
}

// Position returns the floating-point token's position.
func (fl *FloatLiteral) Position() token.Position { return fl.Token.Position }

// String returns the token's spelling rather than formatting the parsed value.
func (fl *FloatLiteral) String() string {
	return fl.Token.Literal
}

// expressionNode makes IntegerLiteral satisfy Expression.
func (il *IntegerLiteral) expressionNode() {}

// TokenLiteral returns the integer token's literal.
func (il *IntegerLiteral) TokenLiteral() string {
	return il.Token.Literal
}

// Position returns the integer token's position.
func (il *IntegerLiteral) Position() token.Position { return il.Token.Position }

// String returns the token's spelling rather than formatting the parsed value.
func (il *IntegerLiteral) String() string {
	return il.Token.Literal
}

// PrefixExpression represents a unary operator before its operand, such as !x.
type PrefixExpression struct {
	// Token is the prefix operator token.
	Token token.Token
	// Operator is the operator's spelling.
	Operator string
	// Right is the operand following the operator.
	Right Expression
}

// expressionNode makes PrefixExpression satisfy Expression.
func (pe *PrefixExpression) expressionNode() {}

// TokenLiteral returns the operator token's literal.
func (pe *PrefixExpression) TokenLiteral() string {
	return pe.Token.Literal
}

// Position returns the prefix operator's position.
func (pe *PrefixExpression) Position() token.Position { return pe.Token.Position }

// String formats the operator and its operand inside parentheses.
func (pe *PrefixExpression) String() string {
	var out bytes.Buffer

	out.WriteString("(")
	out.WriteString(pe.Operator)
	out.WriteString(pe.Right.String())
	out.WriteString(")")

	return out.String()
}

// InfixExpression represents a binary operator between two operands.
type InfixExpression struct {
	// Token is the infix operator token.
	Token token.Token
	// Left is the operand before the operator.
	Left Expression
	// Operator is the operator's spelling.
	Operator string
	// Right is the operand after the operator.
	Right Expression
}

// expressionNode makes InfixExpression satisfy Expression.
func (oe *InfixExpression) expressionNode() {}

// TokenLiteral returns the operator token's literal.
func (oe *InfixExpression) TokenLiteral() string {
	return oe.Token.Literal
}

// Position returns the infix operator's position.
func (oe *InfixExpression) Position() token.Position { return oe.Token.Position }

// String formats the operands and their operator inside parentheses.
func (oe *InfixExpression) String() string {
	var out bytes.Buffer

	out.WriteString("(")
	out.WriteString(oe.Left.String())
	out.WriteByte(' ')
	out.WriteString(oe.Operator)
	out.WriteByte(' ')
	out.WriteString(oe.Right.String())
	out.WriteString(")")

	return out.String()
}

// Boolean represents a true or false literal.
type Boolean struct {
	// Token is the true or false keyword token.
	Token token.Token
	// Value is the parsed Boolean value.
	Value bool
}

// expressionNode makes Boolean satisfy Expression.
func (b *Boolean) expressionNode() {}

// TokenLiteral returns the Boolean keyword token's literal.
func (b *Boolean) TokenLiteral() string {
	return b.Token.Literal
}

// Position returns the Boolean keyword's position.
func (b *Boolean) Position() token.Position { return b.Token.Position }

// String returns the token's spelling rather than formatting Value.
func (b *Boolean) String() string {
	return b.Token.Literal
}

// Null represents the null literal.
type Null struct {
	// Token is the null keyword token.
	Token token.Token
}

// expressionNode makes Null satisfy Expression.
func (b *Null) expressionNode() {}

// TokenLiteral returns the null keyword token's literal.
func (b *Null) TokenLiteral() string {
	return b.Token.Literal
}

// Position returns the null keyword's position.
func (b *Null) Position() token.Position { return b.Token.Position }

// String returns the null keyword token's spelling.
func (b *Null) String() string {
	return b.Token.Literal
}

// IfExpression represents a conditional expression with an optional else branch.
type IfExpression struct {
	// Token is the if keyword token.
	Token token.Token
	// Condition determines which branch is evaluated.
	Condition Expression
	// Consequence is the block evaluated when Condition is truthy.
	Consequence *BlockStatement
	// Alternative is the else block, or nil if there is no else branch.
	// An else-if is represented as a block containing the nested if expression.
	Alternative *BlockStatement
}

// expressionNode makes IfExpression satisfy Expression.
func (ie *IfExpression) expressionNode() {}

// TokenLiteral returns the if keyword token's literal.
func (ie *IfExpression) TokenLiteral() string {
	return ie.Token.Literal
}

// Position returns the if keyword's position.
func (ie *IfExpression) Position() token.Position { return ie.Token.Position }

// String formats the condition and branches for debugging, without adding block braces.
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

// BlockStatement groups a sequence of statements.
type BlockStatement struct {
	// Token is the opening brace token, if the block has one in the source.
	Token token.Token
	// Statements holds the block's statements in order.
	Statements []Statement
}

// statementNode makes BlockStatement satisfy Statement.
func (bs *BlockStatement) statementNode() {}

// TokenLiteral returns the opening brace's literal, or an empty string for a block with no token.
func (bs *BlockStatement) TokenLiteral() string {
	return bs.Token.Literal
}

// Position returns the opening brace's position, or the zero position for a block with no token.
func (bs *BlockStatement) Position() token.Position { return bs.Token.Position }

// String joins the statements' debug representations with newlines and omits the enclosing braces.
func (bs *BlockStatement) String() string {
	var out bytes.Buffer

	for i, s := range bs.Statements {
		if i > 0 {
			out.WriteByte('\n')
		}
		out.WriteString(s.String())
	}

	return out.String()
}

// Parameter declares a required, defaulted, or rest function parameter.
type Parameter struct {
	// Name is the identifier declared by the parameter.
	Name *Identifier
	// Default supplies the value when no argument is provided, or is nil if there is no default.
	Default Expression
	// Rest marks the final parameter that collects remaining arguments.
	Rest bool
}

// String formats the parameter with its default or rest marker, if present.
func (p Parameter) String() string {
	if p.Rest {
		return "..." + p.Name.String()
	}
	if p.Default == nil {
		return p.Name.String()
	}
	return p.Name.String() + " = " + p.Default.String()
}

// FunctionLiteral represents a function defined with fn.
type FunctionLiteral struct {
	// Token is the fn keyword token.
	Token token.Token
	// Parameters lists the declared parameters in order.
	Parameters []Parameter
	// Body is the function's statement block.
	Body *BlockStatement
}

// expressionNode makes FunctionLiteral satisfy Expression.
func (fl *FunctionLiteral) expressionNode() {}

// TokenLiteral returns the fn keyword token's literal.
func (fl *FunctionLiteral) TokenLiteral() string {
	return fl.Token.Literal
}

// Position returns the fn keyword's position.
func (fl *FunctionLiteral) Position() token.Position { return fl.Token.Position }

// String formats the parameter list and function body for debugging, without adding body braces.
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

// CallExpression represents a call to a callable value.
type CallExpression struct {
	// Token is the opening parenthesis token of the argument list.
	Token token.Token
	// Function is the expression that yields the callee.
	Function Expression
	// Arguments lists the argument expressions in call order.
	Arguments []Expression
}

// expressionNode makes CallExpression satisfy Expression.
func (ce *CallExpression) expressionNode() {}

// TokenLiteral returns the opening parenthesis token's literal.
func (ce *CallExpression) TokenLiteral() string {
	return ce.Token.Literal
}

// Position returns the opening parenthesis's position, not the callee's.
func (ce *CallExpression) Position() token.Position { return ce.Token.Position }

// String formats the callee followed by its comma-separated arguments in parentheses.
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

// StringLiteral represents a string value, including keys synthesized from dot selectors.
type StringLiteral struct {
	// Token is the string token or the selector's identifier token.
	Token token.Token
	// Value is the decoded string or the selector's name.
	Value string
}

// expressionNode makes StringLiteral satisfy Expression.
func (sl *StringLiteral) expressionNode() {}

// TokenLiteral returns the token literal, which is decoded text for a string token.
func (sl *StringLiteral) TokenLiteral() string { return sl.Token.Literal }

// Position returns the opening quote's position, or the selector identifier's position.
func (sl *StringLiteral) Position() token.Position { return sl.Token.Position }

// String returns the token literal without adding quotes or escaping its contents.
func (sl *StringLiteral) String() string { return sl.Token.Literal }

// ArrayLiteral represents an array literal.
type ArrayLiteral struct {
	// Token is the opening bracket token.
	Token token.Token
	// Elements lists the element expressions in order.
	Elements []Expression
}

// expressionNode makes ArrayLiteral satisfy Expression.
func (al *ArrayLiteral) expressionNode() {}

// TokenLiteral returns the opening bracket token's literal.
func (al *ArrayLiteral) TokenLiteral() string { return al.Token.Literal }

// Position returns the opening bracket's position.
func (al *ArrayLiteral) Position() token.Position { return al.Token.Position }

// String formats the comma-separated elements inside square brackets.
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

// IndexExpression represents bracket indexing or dot selection.
type IndexExpression struct {
	// Token is the opening bracket or dot token.
	Token token.Token
	// Left is the expression being indexed.
	Left Expression
	// Index is the index expression or the string key from a dot selector.
	Index Expression
}

// expressionNode makes IndexExpression satisfy Expression.
func (ie *IndexExpression) expressionNode() {}

// TokenLiteral returns the opening bracket or dot token's literal.
func (ie *IndexExpression) TokenLiteral() string {
	return ie.Token.Literal
}

// Position returns the opening bracket or dot token's position.
func (ie *IndexExpression) Position() token.Position { return ie.Token.Position }

// String uses parenthesized bracket notation, even for a dot selector.
func (ie *IndexExpression) String() string {
	var out bytes.Buffer

	out.WriteString("(")
	out.WriteString(ie.Left.String())
	out.WriteString("[")
	out.WriteString(ie.Index.String())
	out.WriteString("])")

	return out.String()
}

// SpreadExpression represents an ellipsis and its operand in an array, call, or hash.
type SpreadExpression struct {
	// Token is the ellipsis token.
	Token token.Token
	// Value is the expression being spread.
	Value Expression
}

// expressionNode makes SpreadExpression satisfy Expression.
func (se *SpreadExpression) expressionNode() {}

// TokenLiteral returns the ellipsis token's literal.
func (se *SpreadExpression) TokenLiteral() string { return se.Token.Literal }

// Position returns the ellipsis's position.
func (se *SpreadExpression) Position() token.Position { return se.Token.Position }

// String formats the ellipsis followed by its operand.
func (se *SpreadExpression) String() string { return se.TokenLiteral() + se.Value.String() }

// HashEntry holds a key-value pair or a spread. For a spread, Key is nil and
// Value is a *SpreadExpression.
type HashEntry struct {
	// Key is the key expression, or nil for a spread.
	// Value is the value expression, or the spread expression itself.
	Key, Value Expression
}

// HashLiteral represents a hash literal with key-value and spread entries.
type HashLiteral struct {
	// Token is the opening brace token.
	Token token.Token
	// Pairs lists entries in source order, including spreads.
	Pairs []HashEntry
}

// expressionNode makes HashLiteral satisfy Expression.
func (hl *HashLiteral) expressionNode() {}

// TokenLiteral returns the opening brace token's literal.
func (hl *HashLiteral) TokenLiteral() string {
	return hl.Token.Literal
}

// Position returns the opening brace's position.
func (hl *HashLiteral) Position() token.Position { return hl.Token.Position }

// String formats the entries inside braces in source order.
func (hl *HashLiteral) String() string {
	var out bytes.Buffer
	var pairs []string

	for _, entry := range hl.Pairs {
		if entry.Key == nil {
			pairs = append(pairs, entry.Value.String())
		} else {
			pairs = append(pairs, entry.Key.String()+":"+entry.Value.String())
		}
	}

	out.WriteString("{")
	out.WriteString(strings.Join(pairs, ", "))
	out.WriteString("}")

	return out.String()
}

// AssignmentExpression represents an assignment such as x = 1 or xs[1] = 2.
type AssignmentExpression struct {
	// Token is the assignment operator token.
	Token token.Token
	// Left is the identifier or index expression being assigned to.
	Left Expression
	// Value is the expression whose value is assigned.
	Value Expression
}

// expressionNode makes AssignmentExpression satisfy Expression.
func (ae *AssignmentExpression) expressionNode() {}

// TokenLiteral returns the assignment operator token's literal.
func (ae *AssignmentExpression) TokenLiteral() string {
	return ae.Token.Literal
}

// Position returns the assignment operator's position.
func (ae *AssignmentExpression) Position() token.Position { return ae.Token.Position }

// String formats the assignment with spaces around the operator.
func (ae *AssignmentExpression) String() string {
	var out bytes.Buffer

	out.WriteString(ae.Left.String())
	out.WriteByte(' ')
	out.WriteString(ae.TokenLiteral())
	out.WriteByte(' ')
	out.WriteString(ae.Value.String())

	return out.String()
}

// TryStatement represents a try block followed by a catch block, a finally block, or both.
type TryStatement struct {
	// Token is the try keyword token.
	Token token.Token
	// Body is the block guarded by the try statement.
	Body *BlockStatement
	// CatchName is the name bound to the caught error, or nil if no name is declared.
	CatchName *Identifier
	// Catch is the error handling block, or nil if omitted.
	Catch *BlockStatement
	// Finally is the cleanup block, or nil if omitted.
	Finally *BlockStatement
}

// statementNode makes TryStatement satisfy Statement.
func (s *TryStatement) statementNode() {}

// TokenLiteral returns the try keyword token's literal.
func (s *TryStatement) TokenLiteral() string { return s.Token.Literal }

// Position returns the try keyword's position.
func (s *TryStatement) Position() token.Position { return s.Token.Position }

// String formats the try block and any catch or finally clauses for debugging.
func (s *TryStatement) String() string {
	var out strings.Builder
	out.WriteString("try { ")
	out.WriteString(s.Body.String())
	out.WriteString(" }")
	if s.Catch != nil {
		out.WriteString(" catch")
		if s.CatchName != nil {
			out.WriteString(" (")
			out.WriteString(s.CatchName.String())
			out.WriteByte(')')
		}
		out.WriteString(" { ")
		out.WriteString(s.Catch.String())
		out.WriteString(" }")
	}
	if s.Finally != nil {
		out.WriteString(" finally { ")
		out.WriteString(s.Finally.String())
		out.WriteString(" }")
	}
	return out.String()
}

// ThrowStatement represents a statement that raises an error.
type ThrowStatement struct {
	// Token is the throw keyword token.
	Token token.Token
	// Value is the expression supplied to throw.
	Value Expression
}

// statementNode makes ThrowStatement satisfy Statement.
func (s *ThrowStatement) statementNode() {}

// TokenLiteral returns the throw keyword token's literal.
func (s *ThrowStatement) TokenLiteral() string { return s.Token.Literal }

// Position returns the throw keyword's position.
func (s *ThrowStatement) Position() token.Position { return s.Token.Position }

// String formats the throw keyword and its value, if present.
func (s *ThrowStatement) String() string {
	if s.Value == nil {
		return s.TokenLiteral()
	}
	return s.TokenLiteral() + " " + s.Value.String()
}

// DeleteStatement removes one or more bindings or indexed items.
type DeleteStatement struct {
	// Token is the del keyword token.
	Token token.Token
	// Targets lists the bindings and indexed items in deletion order.
	Targets []Expression
}

// statementNode makes DeleteStatement satisfy Statement.
func (s *DeleteStatement) statementNode() {}

// TokenLiteral returns the del keyword token's literal.
func (s *DeleteStatement) TokenLiteral() string { return s.Token.Literal }

// Position returns the del keyword's position.
func (s *DeleteStatement) Position() token.Position { return s.Token.Position }

// String formats the deletion targets separated by commas.
func (s *DeleteStatement) String() string {
	targets := make([]string, len(s.Targets))
	for i, target := range s.Targets {
		targets[i] = target.String()
	}
	return s.TokenLiteral() + " " + strings.Join(targets, ", ")
}

// Comment represents a line comment introduced by #.
type Comment struct {
	// Token is the comment's token.HASH token.
	Token token.Token
	// Value is the text after #, excluding the line ending.
	Value string
}

// statementNode makes Comment satisfy Statement so it can appear in a statement list.
func (c *Comment) statementNode() {}

// TokenLiteral returns the comment token's text, without the leading #.
func (c *Comment) TokenLiteral() string { return c.Token.Literal }

// Position returns the position of the leading #.
func (c *Comment) Position() token.Position { return c.Token.Position }

// String joins the token literal and Value with a space for debugging; it does not restore the #.
func (c *Comment) String() string {
	var out bytes.Buffer

	out.WriteString(c.TokenLiteral())
	out.WriteByte(' ')
	out.WriteString(c.Value)

	return out.String()
}
