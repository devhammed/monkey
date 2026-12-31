// Package typing provides runtime argument checks for Monkey calls.
package typing

import (
	"fmt"
	"monkey/object"
)

// CheckFunc validates the arguments to the named callable and returns an error if they are invalid.
type CheckFunc func(name string, args []object.Object) error

// Check runs checks in order, returning the first error or nil if all checks pass.
func Check(name string, args []object.Object, checks ...CheckFunc) error {
	for _, check := range checks {
		if err := check(name, args); err != nil {
			return err
		}
	}

	return nil
}

// argumentWord selects the singular or plural noun for a count diagnostic.
func argumentWord(n int) string {
	if n == 1 {
		return "argument"
	}
	return "arguments"
}

// ExactArgs returns a check that requires exactly n arguments.
func ExactArgs(n int) CheckFunc {
	return func(name string, args []object.Object) error {
		if len(args) != n {
			return fmt.Errorf(
				"%s: expected exactly %d %s (%d given)",
				name, n, argumentWord(n), len(args),
			)
		}

		return nil
	}
}

// MinimumArgs returns a check that requires at least n arguments.
func MinimumArgs(n int) CheckFunc {
	return func(name string, args []object.Object) error {
		if len(args) < n {
			return fmt.Errorf(
				"%s: expected at least %d %s (%d given)",
				name, n, argumentWord(n), len(args),
			)
		}

		return nil
	}
}

// RangeOfArgs returns a check that requires between n and m arguments, inclusive.
func RangeOfArgs(n, m int) CheckFunc {
	return func(name string, args []object.Object) error {
		if len(args) < n || len(args) > m {
			return fmt.Errorf(
				"%s: expected between %d and %d arguments (%d given)",
				name, n, m, len(args),
			)
		}

		return nil
	}
}

// AnyType tells WithTypes to skip the type check at that argument position.
const AnyType object.Type = ""

// WithTypes returns a check that compares each argument's type with the
// corresponding entry in types, skipping AnyType entries. It does not check
// argument count: missing arguments and arguments beyond types are ignored.
func WithTypes(types ...object.Type) CheckFunc {
	return func(name string, args []object.Object) error {
		for i, t := range types {
			if t != AnyType && i < len(args) && args[i].Type() != t {
				return fmt.Errorf(
					"%s: expected argument #%d to be `%s`, got `%s`",
					name, i+1, t, args[i].Type(),
				)
			}
		}

		return nil
	}
}

// AllOfType returns a check that requires every supplied argument to have type t.
// The check accepts an empty argument list.
func AllOfType(t object.Type) CheckFunc {
	return func(name string, args []object.Object) error {
		for i, arg := range args {
			if arg.Type() != t {
				return fmt.Errorf(
					"%s: expected argument #%d to be `%s`, got `%s`",
					name, i+1, t, arg.Type(),
				)
			}
		}

		return nil
	}
}
