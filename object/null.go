package object

// Null represents the Monkey null value.
type Null struct{}

// Type returns NULL_OBJ.
func (n *Null) Type() Type {
	return NULL_OBJ
}

// Inspect returns "null".
func (n *Null) Inspect() string {
	return "null"
}
