package object

import (
	"bytes"
	"strings"
)

// Array is an ordered sequence of Monkey objects.
type Array struct {
	// Elements holds the objects in index order.
	Elements []Object
}

// Type returns ARRAY_OBJ.
func (ao *Array) Type() Type {
	return ARRAY_OBJ
}

// Inspect joins the elements' inspection strings with commas and encloses them in brackets.
func (ao *Array) Inspect() string {
	var out bytes.Buffer
	var elements []string

	for _, e := range ao.Elements {
		elements = append(elements, e.Inspect())
	}

	out.WriteString("[")
	out.WriteString(strings.Join(elements, ", "))
	out.WriteString("]")

	return out.String()
}
