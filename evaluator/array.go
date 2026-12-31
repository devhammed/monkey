package evaluator

import (
	"cmp"
	"slices"
	"strings"

	"monkey/object"
	"monkey/typing"
)

const (
	// sortAscending is the string value of ASC and the default ordering.
	sortAscending = "asc"
	// sortDescending is the string value of DESC, which reverses the default ordering.
	sortDescending = "desc"
)

func init() {
	builtins["ASC"] = &object.String{Value: sortAscending}

	builtins["DESC"] = &object.String{Value: sortDescending}

	builtins["range"] = &object.Builtin{
		Fn: func(env *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check(
				"range",
				args,
				typing.RangeOfArgs(2, 3),
				typing.AllOfType(object.INTEGER_OBJ),
			); err != nil {
				return newError("%s", err.Error())
			}

			step := int64(1)
			end := args[1].(*object.Integer)
			start := args[0].(*object.Integer)

			if len(args) == 3 {
				s := args[2].(*object.Integer)
				step = s.Value
			}

			if step <= 0 {
				return newError("range: step must be positive, got %d", step)
			}
			var arr []object.Object
			for i := start.Value; i < end.Value; {
				arr = append(arr, &object.Integer{Value: i})
				next := i + step
				if next <= i {
					break
				}
				i = next
			}

			return &object.Array{Elements: arr}
		},
	}

	builtins["array_first"] = &object.Builtin{
		Fn: func(env *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("array_first", args, typing.ExactArgs(1), typing.WithTypes(object.ARRAY_OBJ)); err != nil {
				return newError("%s", err.Error())
			}

			arr := args[0].(*object.Array)
			if len(arr.Elements) > 0 {
				return arr.Elements[0]
			}
			return NULL
		},
	}

	builtins["array_last"] = &object.Builtin{
		Fn: func(env *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("array_last", args, typing.ExactArgs(1), typing.WithTypes(object.ARRAY_OBJ)); err != nil {
				return newError("%s", err.Error())
			}

			arr := args[0].(*object.Array)
			if len(arr.Elements) > 0 {
				return arr.Elements[len(arr.Elements)-1]
			}
			return NULL
		},
	}

	builtins["array_rest"] = &object.Builtin{
		Fn: func(env *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("array_rest", args, typing.ExactArgs(1), typing.WithTypes(object.ARRAY_OBJ)); err != nil {
				return newError("%s", err.Error())
			}

			arr := args[0].(*object.Array)
			if len(arr.Elements) > 0 {
				elements := make([]object.Object, len(arr.Elements)-1)
				copy(elements, arr.Elements[1:])
				return &object.Array{Elements: elements}
			}
			return NULL
		},
	}

	builtins["array_push"] = &object.Builtin{
		Fn: func(env *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("array_push", args, typing.ExactArgs(2), typing.WithTypes(object.ARRAY_OBJ)); err != nil {
				return newError("%s", err.Error())
			}

			arr := args[0].(*object.Array)
			elements := make([]object.Object, len(arr.Elements)+1)
			copy(elements, arr.Elements)
			elements[len(arr.Elements)] = args[1]
			arr.Elements = elements
			return NULL
		},
	}

	builtins["array_map"] = &object.Builtin{
		Fn: func(env *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("array_map", args, typing.ExactArgs(2), typing.WithTypes(object.ARRAY_OBJ)); err != nil {
				return newError("%s", err.Error())
			}
			if !isCallable(args[1]) {
				return newError("array_map: second argument must be callable, got %s", args[1].Type())
			}

			input := arrayCallbackInput(args[0])
			elements := make([]object.Object, len(input))
			for i, element := range input {
				value := applyFunction(args[1], []object.Object{element, &object.Integer{Value: int64(i)}}, env, object.CallFrame{Name: "array_map callback"})
				if isRaisedError(value) {
					return value
				}
				elements[i] = value
			}
			return &object.Array{Elements: elements}
		},
	}

	builtins["array_each"] = &object.Builtin{
		Fn: func(env *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("array_each", args, typing.ExactArgs(2), typing.WithTypes(object.ARRAY_OBJ)); err != nil {
				return newError("%s", err.Error())
			}
			if !isCallable(args[1]) {
				return newError("array_each: second argument must be callable, got %s", args[1].Type())
			}

			for i, element := range arrayCallbackInput(args[0]) {
				value := applyFunction(args[1], []object.Object{element, &object.Integer{Value: int64(i)}}, env, object.CallFrame{Name: "array_each callback"})
				if isRaisedError(value) {
					return value
				}
			}
			return NULL
		},
	}

	builtins["array_reduce"] = &object.Builtin{
		Fn: func(env *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check(
				"array_reduce",
				args,
				typing.ExactArgs(3),
				typing.WithTypes(object.ARRAY_OBJ),
			); err != nil {
				return newError("%s", err.Error())
			}

			if !isCallable(args[1]) {
				return newError("array_reduce: second argument must be callable, got %s",
					args[1].Type())
			}

			elements := arrayCallbackInput(args[0])
			acc := args[2]

			for i := range elements {
				acc = applyFunction(args[1], []object.Object{acc, elements[i], &object.Integer{Value: int64(i)}}, env, object.CallFrame{Name: "array_reduce callback"})
				if isRaisedError(acc) {
					return acc
				}
			}

			return acc
		},
	}

	builtins["array_copy"] = &object.Builtin{
		Fn: func(env *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("array_copy", args, typing.ExactArgs(1), typing.WithTypes(object.ARRAY_OBJ)); err != nil {
				return newError("%s", err.Error())
			}

			elements := make([]object.Object, len(args[0].(*object.Array).Elements))

			copy(elements, args[0].(*object.Array).Elements)

			return &object.Array{Elements: elements}
		},
	}

	builtins["array_pop"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("array_pop", args, typing.ExactArgs(1), typing.WithTypes(object.ARRAY_OBJ)); err != nil {
				return newError("%s", err.Error())
			}

			arr := args[0].(*object.Array)
			if len(arr.Elements) == 0 {
				return NULL
			}

			last := len(arr.Elements) - 1
			value := arr.Elements[last]
			arr.Elements[last] = nil
			arr.Elements = arr.Elements[:last]
			return value
		},
	}

	builtins["array_shift"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("array_shift", args, typing.ExactArgs(1), typing.WithTypes(object.ARRAY_OBJ)); err != nil {
				return newError("%s", err.Error())
			}

			arr := args[0].(*object.Array)
			if len(arr.Elements) == 0 {
				return NULL
			}

			value := arr.Elements[0]
			last := copy(arr.Elements, arr.Elements[1:])
			arr.Elements[last] = nil
			arr.Elements = arr.Elements[:last]
			return value
		},
	}

	builtins["array_unshift"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("array_unshift", args, typing.MinimumArgs(2), typing.WithTypes(object.ARRAY_OBJ)); err != nil {
				return newError("%s", err.Error())
			}

			arr := args[0].(*object.Array)
			values := args[1:]
			elements := make([]object.Object, len(values)+len(arr.Elements))
			copy(elements, values)
			copy(elements[len(values):], arr.Elements)
			arr.Elements = elements
			return NULL
		},
	}

	builtins["array_reverse"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("array_reverse", args, typing.ExactArgs(1), typing.WithTypes(object.ARRAY_OBJ)); err != nil {
				return newError("%s", err.Error())
			}

			elements := slices.Clone(args[0].(*object.Array).Elements)
			slices.Reverse(elements)
			return &object.Array{Elements: elements}
		},
	}

	builtins["array_slice"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("array_slice", args, typing.RangeOfArgs(2, 3), typing.WithTypes(object.ARRAY_OBJ, object.INTEGER_OBJ, object.INTEGER_OBJ)); err != nil {
				return newError("%s", err.Error())
			}

			elements := args[0].(*object.Array).Elements
			start, end := sliceBounds(len(elements), args)
			return &object.Array{Elements: slices.Clone(elements[start:end])}
		},
	}

	builtins["array_concat"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("array_concat", args, typing.MinimumArgs(1), typing.AllOfType(object.ARRAY_OBJ)); err != nil {
				return newError("%s", err.Error())
			}

			size := 0
			for _, arg := range args {
				size += len(arg.(*object.Array).Elements)
			}
			elements := make([]object.Object, 0, size)
			for _, arg := range args {
				elements = append(elements, arg.(*object.Array).Elements...)
			}
			return &object.Array{Elements: elements}
		},
	}

	builtins["array_index"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("array_index", args, typing.ExactArgs(2), typing.WithTypes(object.ARRAY_OBJ)); err != nil {
				return newError("%s", err.Error())
			}

			return &object.Integer{Value: int64(arrayIndex(args[0].(*object.Array), args[1]))}
		},
	}

	builtins["array_contains"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("array_contains", args, typing.ExactArgs(2), typing.WithTypes(object.ARRAY_OBJ)); err != nil {
				return newError("%s", err.Error())
			}

			return nativeBoolToBooleanObject(arrayIndex(args[0].(*object.Array), args[1]) >= 0)
		},
	}

	builtins["array_filter"] = &object.Builtin{
		Fn: func(env *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("array_filter", args, typing.ExactArgs(2), typing.WithTypes(object.ARRAY_OBJ)); err != nil {
				return newError("%s", err.Error())
			}

			callback := args[1]
			if !isCallable(callback) {
				return newError("array_filter: second argument must be callable, got %s", callback.Type())
			}

			var elements []object.Object
			for i, element := range arrayCallbackInput(args[0]) {
				value := applyFunction(callback, []object.Object{element, &object.Integer{Value: int64(i)}}, env, object.CallFrame{Name: "array_filter callback"})
				if isRaisedError(value) {
					return value
				}
				if isTruthy(value) {
					elements = append(elements, element)
				}
			}
			return &object.Array{Elements: elements}
		},
	}

	builtins["array_join"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("array_join", args, typing.RangeOfArgs(1, 2), typing.WithTypes(object.ARRAY_OBJ, object.STRING_OBJ)); err != nil {
				return newError("%s", err.Error())
			}

			separator := ""
			if len(args) == 2 {
				separator = args[1].(*object.String).Value
			}

			elements := args[0].(*object.Array).Elements
			parts := make([]string, len(elements))
			for i, element := range elements {
				part, ok := element.(*object.String)
				if !ok {
					return newError("array_join: expected element at index %d to be `STRING`, got `%s`", i, element.Type())
				}
				parts[i] = part.Value
			}
			return &object.String{Value: strings.Join(parts, separator)}
		},
	}

	builtins["array_sort"] = &object.Builtin{
		Fn: func(env *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("array_sort", args, typing.RangeOfArgs(1, 2), typing.WithTypes(object.ARRAY_OBJ)); err != nil {
				return newError("%s", err.Error())
			}

			var descending bool
			var comparator object.Object
			if len(args) == 2 {
				switch option := args[1].(type) {
				case *object.String:
					switch option.Value {
					case sortAscending:
					case sortDescending:
						descending = true
					default:
						return newError("array_sort: second argument must be ASC, DESC, or a function, got %q", option.Value)
					}
				case *object.Function, *object.Builtin:
					comparator = option
				default:
					return newError("array_sort: second argument must be ASC, DESC, or a function, got %s", option.Type())
				}
			}

			elements := slices.Clone(args[0].(*object.Array).Elements)
			if comparator != nil {
				var compareErr *object.Error
				slices.SortStableFunc(elements, func(a, b object.Object) int {
					// The sort API cannot return an error. Stop calling Monkey after the first one.
					if compareErr != nil {
						return 0
					}
					value := applyFunction(comparator, []object.Object{a, b}, env, object.CallFrame{Name: "array_sort comparator"})
					if err, raised := object.AsRaisedError(value); raised {
						compareErr = err
						return 0
					}
					switch value := value.(type) {
					case *object.Integer:
						return cmp.Compare(value.Value, 0)
					case *object.Float:
						if isFiniteMathFloat(value.Value) {
							return cmp.Compare(value.Value, 0)
						}
						compareErr = newError("array_sort: comparator must return a finite number")
					default:
						compareErr = newError("array_sort: comparator must return an INTEGER or FLOAT, got %s", value.Type())
					}
					return 0
				})
				if compareErr != nil {
					return compareErr
				}
				return &object.Array{Elements: elements}
			}
			if len(elements) == 0 {
				return &object.Array{Elements: elements}
			}

			stringSort := elements[0].Type() == object.STRING_OBJ
			for i, element := range elements {
				if stringSort && element.Type() == object.STRING_OBJ {
					continue
				}
				if !stringSort && isNumeric(element) {
					if value, ok := element.(*object.Float); ok && !isFiniteMathFloat(value.Value) {
						return newError("array_sort: element at index %d must be finite", i)
					}
					continue
				}
				return newError("array_sort: expected only strings or only numbers, got %s at index %d", element.Type(), i)
			}

			slices.SortStableFunc(elements, func(a, b object.Object) int {
				if descending {
					a, b = b, a
				}
				if stringSort {
					return strings.Compare(a.(*object.String).Value, b.(*object.String).Value)
				}
				return compareMathNumbers(a, b)
			})
			return &object.Array{Elements: elements}
		},
	}
}

// arrayCallbackInput copies the element slice before iteration so callback
// mutations cannot change which original elements are visited.
func arrayCallbackInput(value object.Object) []object.Object {
	return slices.Clone(value.(*object.Array).Elements)
}

// arrayIndex returns the first index that matches according to Monkey's
// equality rules, or -1 if the array has no match.
func arrayIndex(arr *object.Array, value object.Object) int {
	for i, element := range arr.Elements {
		if evalInfixExpression("==", element, value) == TRUE {
			return i
		}
	}
	return -1
}
