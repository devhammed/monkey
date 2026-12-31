// Package object defines Monkey runtime values and their evaluation environments.
package object

// Type identifies the runtime type of a Monkey object.
type Type string

const (
	// INTEGER_OBJ identifies an Integer.
	INTEGER_OBJ Type = "INTEGER"
	// FLOAT_OBJ identifies a Float.
	FLOAT_OBJ Type = "FLOAT"
	// BOOLEAN_OBJ identifies a Boolean.
	BOOLEAN_OBJ Type = "BOOLEAN"
	// NULL_OBJ identifies a Null.
	NULL_OBJ Type = "NULL"
	// RETURN_VALUE_OBJ identifies a ReturnValue wrapper.
	RETURN_VALUE_OBJ Type = "RETURN_VALUE"
	// ERROR_OBJ identifies an Error, raised or unraised.
	ERROR_OBJ Type = "ERROR"
	// FUNCTION_OBJ identifies a user-defined Function.
	FUNCTION_OBJ Type = "FUNCTION"
	// STRING_OBJ identifies a String.
	STRING_OBJ Type = "STRING"
	// BUILTIN_OBJ identifies a Builtin function.
	BUILTIN_OBJ Type = "BUILTIN"
	// RESOURCE_OBJ identifies a Resource.
	RESOURCE_OBJ Type = "RESOURCE"
	// ARRAY_OBJ identifies an Array.
	ARRAY_OBJ Type = "ARRAY"
	// HASH_OBJ identifies a Hash.
	HASH_OBJ Type = "HASH"
)

// Immutable is implemented by value objects that can be copied by the evaluator.
type Immutable interface {
	// Clone returns a new object with the same value.
	Clone() Object
}

// Object is the common interface for Monkey runtime values.
type Object interface {
	// Type returns the object's runtime type tag.
	Type() Type
	// Inspect returns a human-readable representation of the object.
	Inspect() string
}
