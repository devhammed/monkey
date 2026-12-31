package typing

import (
	"fmt"
	"monkey/object"
)

type CheckFunc func(name string, args []object.Object) error

func Check(name string, args []object.Object, checks ...CheckFunc) error {
	for _, check := range checks {
		if err := check(name, args); err != nil {
			return err
		}
	}

	return nil
}

func argumentWord(n int) string {
	if n == 1 {
		return "argument"
	}
	return "arguments"
}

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

// AnyType tells WithTypes to skip validation for that argument.
const AnyType object.Type = ""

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
