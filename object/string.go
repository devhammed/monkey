package object

import "hash/fnv"

// String is a Monkey string value.
type String struct {
	// Value is the underlying Go string.
	Value string
}

// Type returns STRING_OBJ.
func (s *String) Type() Type {
	return STRING_OBJ
}

// Inspect returns the string as-is, without adding quotes or escaping it.
func (s *String) Inspect() string {
	return s.Value
}

// Clone returns a new String with the same value.
func (s *String) Clone() Object {
	return &String{Value: s.Value}
}

// HashKey uses the 64-bit FNV-1a hash of the string's bytes.
func (s *String) HashKey() (HashKey, error) {
	h := fnv.New64a()
	_, err := h.Write([]byte(s.Value))
	if err != nil {
		return HashKey{}, err
	}

	return HashKey{Type: s.Type(), Value: h.Sum64()}, nil
}
