package object

import "fmt"

// Integer is a Monkey signed 64-bit integer.
type Integer struct {
	// Value is the underlying Go int64.
	Value int64
}

// Type returns INTEGER_OBJ.
func (i *Integer) Type() Type {
	return INTEGER_OBJ
}

// Inspect returns the base-10 representation of the value.
func (i *Integer) Inspect() string {
	return fmt.Sprintf("%d", i.Value)
}

// Clone returns a new Integer with the same value.
func (i *Integer) Clone() Object {
	return &Integer{Value: i.Value}
}

// HashKey uses the integer value converted to uint64.
func (i *Integer) HashKey() (HashKey, error) {
	return HashKey{Type: i.Type(), Value: uint64(i.Value)}, nil
}
