package object

// BuiltinFunction implements a Monkey builtin in Go. It receives the calling
// environment and the evaluated arguments.
type BuiltinFunction func(env *Environment, args ...Object) Object

// Builtin is a callable Monkey object backed by a Go function.
type Builtin struct {
	// Fn implements the builtin.
	Fn BuiltinFunction
}

// Type returns BUILTIN_OBJ.
func (b *Builtin) Type() Type {
	return BUILTIN_OBJ
}

// Inspect returns the placeholder "<builtin function>".
func (b *Builtin) Inspect() string {
	return "<builtin function>"
}
