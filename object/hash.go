package object

import (
	"bytes"
	"fmt"
	"strings"
)

// HashKey identifies an entry in a Monkey hash by object type and a numeric key.
type HashKey struct {
	// Type is the type of the object used as the key.
	Type Type
	// Value is the type-specific numeric representation of the key.
	Value uint64
}

// Hashable is implemented by objects that can serve as Monkey hash keys.
type Hashable interface {
	// HashKey returns the key used to store or look up the object in a Hash,
	// or an error if the key cannot be computed.
	HashKey() (HashKey, error)
}

// HashPair holds an entry's original key and associated value.
type HashPair struct {
	// Key is the original object, not its computed HashKey.
	Key Object
	// Value is the object associated with Key.
	Value Object
}

// Hash is a Monkey associative collection of key-value pairs.
type Hash struct {
	// Pairs maps computed hash keys to their entries.
	Pairs map[HashKey]HashPair
}

// Type returns HASH_OBJ.
func (h *Hash) Type() Type {
	return HASH_OBJ
}

// Inspect formats the entries as key-value pairs in braces, in unspecified order.
func (h *Hash) Inspect() string {
	var out bytes.Buffer
	var pairs []string

	for _, pair := range h.Pairs {
		pairs = append(pairs, fmt.Sprintf("%s: %s",
			pair.Key.Inspect(), pair.Value.Inspect()))
	}

	out.WriteString("{")
	out.WriteString(strings.Join(pairs, ", "))
	out.WriteString("}")

	return out.String()
}
