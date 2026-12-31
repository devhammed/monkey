package object

import "fmt"

// Boolean is a Monkey truth value.
type Boolean struct {
	// Value is the underlying Go boolean.
	Value bool
}

// Type returns BOOLEAN_OBJ.
func (b *Boolean) Type() Type {
	return BOOLEAN_OBJ
}

// Clone returns a new Boolean with the same value.
func (b *Boolean) Clone() Object {
	return &Boolean{Value: b.Value}
}

// Inspect returns "true" or "false".
func (b *Boolean) Inspect() string {
	return fmt.Sprintf("%t", b.Value)
}

// HashKey returns a boolean key with value 1 for true or 0 for false.
func (b *Boolean) HashKey() (HashKey, error) {
	var value uint64

	if b.Value {
		value = 1
	} else {
		value = 0
	}

	return HashKey{Type: b.Type(), Value: value}, nil
}
