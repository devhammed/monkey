package object

import (
	"fmt"
	"math"
)

// Float is a Monkey double-precision floating-point value.
type Float struct {
	// Value is the underlying Go float64.
	Value float64
}

// Type returns FLOAT_OBJ.
func (f *Float) Type() Type {
	return FLOAT_OBJ
}

// Inspect formats the value using Go's %g verb.
func (f *Float) Inspect() string {
	return fmt.Sprintf("%g", f.Value)
}

// Clone returns a new Float with the same value.
func (f *Float) Clone() Object {
	return &Float{Value: f.Value}
}

// HashKey uses the float's bit representation, treating positive and negative zero alike.
func (f *Float) HashKey() (HashKey, error) {
	value := f.Value
	// Keep equal positive and negative zero values in the same hash bucket.
	if value == 0 {
		value = 0
	}
	return HashKey{Type: f.Type(), Value: math.Float64bits(value)}, nil
}
