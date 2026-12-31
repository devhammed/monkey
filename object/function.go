package object

import (
	"bytes"
	"monkey/ast"
	"strings"
)

// ReturnValue wraps the result of a Monkey return statement during evaluation.
type ReturnValue struct {
	// Value is the result carried by the return statement.
	Value Object
}

// Type returns RETURN_VALUE_OBJ.
func (rv *ReturnValue) Type() Type {
	return RETURN_VALUE_OBJ
}

// Inspect returns the wrapped object's inspection string.
func (rv *ReturnValue) Inspect() string {
	return rv.Value.Inspect()
}

// Function is a user-defined Monkey function with its lexical environment.
type Function struct {
	// Parameters holds the declared parameters in order.
	Parameters []ast.Parameter
	// Body is the block evaluated when the function is called.
	Body *ast.BlockStatement
	// Env is the lexical environment captured when the function was created.
	Env *Environment
}

// Type returns FUNCTION_OBJ.
func (f *Function) Type() Type {
	return FUNCTION_OBJ
}

// Inspect formats the parameter list and body as a Monkey function literal.
func (f *Function) Inspect() string {
	var out bytes.Buffer
	var params []string

	for _, p := range f.Parameters {
		params = append(params, p.String())
	}

	out.WriteString("fn")
	out.WriteString("(")
	out.WriteString(strings.Join(params, ", "))
	out.WriteString(") {\n")
	out.WriteString(f.Body.String())
	out.WriteString("\n}")

	return out.String()
}
